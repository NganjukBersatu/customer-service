package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/NganjukBersatu/customer-service/backend/internal/auth/authdb"
)

const (
	dbTimeout      = 5 * time.Second
	tokenBytes     = 32
	maxUsernameLen = 50

	// Gagal ke-5 dan seterusnya dikunci: 30 detik, lalu dua kali lipat, maksimal 15 menit.
	lockFromFailures = 5
	lockBaseSeconds  = 30.0
	lockMaxSeconds   = 900.0
)

var (
	errInvalidCredentials = errors.New("invalid credentials")
	errNoSession          = errors.New("no active session")

	ErrUsernameLength  = errors.New("username must be 1-50 characters")
	ErrPasswordLength  = errors.New("password must be 8-128 characters")
	ErrOtherUserExists = errors.New("another handler account already exists")
)

// lockedError berarti akun sedang dikunci karena terlalu banyak gagal login.
type lockedError struct{ retryAfter time.Duration }

func (e *lockedError) Error() string { return "account temporarily locked" }

type User struct {
	ID       string
	Username string
}

type Service struct {
	q         *authdb.Queries
	idle      time.Duration
	max       time.Duration
	dummyHash string
}

func NewService(db authdb.DBTX, idle, max time.Duration) (*Service, error) {
	// Hash tiruan dipakai saat username tidak ada, supaya waktu responsnya sama.
	dummy, err := HashPassword("dummy-password-for-timing")
	if err != nil {
		return nil, fmt.Errorf("new auth service: %w", err)
	}
	return &Service{q: authdb.New(db), idle: idle, max: max, dummyHash: dummy}, nil
}

func normalizeUsername(u string) string { return strings.ToLower(strings.TrimSpace(u)) }

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() (string, error) {
	b := make([]byte, tokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// login memeriksa username dan kata sandi lalu membuat sesi baru; token asli hanya dikembalikan sekali.
func (s *Service) login(ctx context.Context, username, password string) (string, User, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	row, err := s.q.GetUserByUsername(ctx, normalizeUsername(username))
	if errors.Is(err, pgx.ErrNoRows) {
		_ = VerifyPassword(s.dummyHash, password)
		return "", User{}, errInvalidCredentials
	}
	if err != nil {
		return "", User{}, fmt.Errorf("get user: %w", err)
	}

	if row.LockSecondsLeft > 0 {
		return "", User{}, &lockedError{retryAfter: time.Duration(row.LockSecondsLeft * float64(time.Second))}
	}

	if !VerifyPassword(row.PasswordHash, password) {
		err := s.q.RecordFailedLogin(ctx, authdb.RecordFailedLoginParams{
			ID:          row.ID,
			LockFrom:    lockFromFailures,
			BaseSeconds: lockBaseSeconds,
			MaxSeconds:  lockMaxSeconds,
		})
		if err != nil {
			return "", User{}, fmt.Errorf("record failed login: %w", err)
		}
		return "", User{}, errInvalidCredentials
	}

	token, err := newToken()
	if err != nil {
		return "", User{}, err
	}
	if err := s.q.ResetLoginState(ctx, row.ID); err != nil {
		return "", User{}, fmt.Errorf("reset login state: %w", err)
	}
	err = s.q.CreateSession(ctx, authdb.CreateSessionParams{
		UserID:     row.ID,
		TokenHash:  hashToken(token),
		MaxSeconds: s.max.Seconds(),
	})
	if err != nil {
		return "", User{}, fmt.Errorf("create session: %w", err)
	}
	return token, User{ID: row.ID, Username: row.Username}, nil
}

// authenticate memeriksa token sesi: belum dicabut, belum lewat 12 jam, dan belum menganggur terlalu lama.
func (s *Service) authenticate(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, errNoSession
	}
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	row, err := s.q.GetActiveSession(ctx, authdb.GetActiveSessionParams{
		TokenHash:   hashToken(token),
		IdleSeconds: s.idle.Seconds(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, errNoSession
	}
	if err != nil {
		return User{}, fmt.Errorf("get session: %w", err)
	}
	if err := s.q.TouchSession(ctx, row.ID); err != nil {
		return User{}, fmt.Errorf("touch session: %w", err)
	}
	return User{ID: row.UserID, Username: row.Username}, nil
}

func (s *Service) logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()
	if err := s.q.RevokeSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

// SetUser membuat satu-satunya akun penangan, atau mengganti kata sandinya bila username sudah ada.
func (s *Service) SetUser(ctx context.Context, username, password string) (bool, error) {
	username = normalizeUsername(username)
	if n := utf8.RuneCountInString(username); n < 1 || n > maxUsernameLen {
		return false, ErrUsernameLength
	}
	if n := utf8.RuneCountInString(password); n < MinPasswordLen || n > MaxPasswordLen {
		return false, ErrPasswordLength
	}

	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	hash, err := HashPassword(password)
	if err != nil {
		return false, err
	}

	row, err := s.q.GetUserByUsername(ctx, username)
	if err == nil {
		err = s.q.ResetPassword(ctx, authdb.ResetPasswordParams{PasswordHash: hash, ID: row.ID})
		if err != nil {
			return false, fmt.Errorf("reset password: %w", err)
		}
		if err := s.q.RevokeUserSessions(ctx, row.ID); err != nil {
			return false, fmt.Errorf("revoke user sessions: %w", err)
		}
		return false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false, fmt.Errorf("get user: %w", err)
	}

	total, err := s.q.CountUsers(ctx)
	if err != nil {
		return false, fmt.Errorf("count users: %w", err)
	}
	if total > 0 {
		return false, ErrOtherUserExists
	}
	if err := s.q.CreateUser(ctx, authdb.CreateUserParams{Username: username, PasswordHash: hash}); err != nil {
		return false, fmt.Errorf("create user: %w", err)
	}
	return true, nil
}
