package auth

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/NganjukBersatu/customer-service/backend/internal/auth/authdb"
)

const uniqueViolation = "23505"

var (
	errWrongPassword = errors.New("current password is wrong")
	errUsernameTaken = errors.New("username already taken")
)

// updateUsername mengganti username akun yang sedang login.
func (s *Service) updateUsername(ctx context.Context, userID, username string) (User, error) {
	username = normalizeUsername(username)
	if n := utf8.RuneCountInString(username); n < 1 || n > maxUsernameLen {
		return User{}, ErrUsernameLength
	}

	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	err := s.q.UpdateProfileUsername(ctx, authdb.UpdateProfileUsernameParams{Username: username, ID: userID})
	var pgErr *pgconn.PgError
	switch {
	case err == nil:
		return User{ID: userID, Username: username}, nil
	case errors.As(err, &pgErr) && pgErr.Code == uniqueViolation:
		return User{}, errUsernameTaken
	default:
		return User{}, fmt.Errorf("update username: %w", err)
	}
}

// changePassword mengganti kata sandi setelah memeriksa kata sandi lama,
// lalu mencabut semua sesi lain. Sesi yang sedang dipakai tetap berlaku.
func (s *Service) changePassword(ctx context.Context, userID, token, current, next string) error {
	if n := utf8.RuneCountInString(next); n < MinPasswordLen || n > MaxPasswordLen {
		return ErrPasswordLength
	}

	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	row, err := s.q.GetProfileByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNoSession
	}
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}
	if !VerifyPassword(row.PasswordHash, current) {
		return errWrongPassword
	}

	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	if err := s.q.ResetPassword(ctx, authdb.ResetPasswordParams{PasswordHash: hash, ID: userID}); err != nil {
		return fmt.Errorf("reset password: %w", err)
	}
	err = s.q.RevokeSessionsExcept(ctx, authdb.RevokeSessionsExceptParams{
		UserID:    userID,
		TokenHash: hashToken(token),
	})
	if err != nil {
		return fmt.Errorf("revoke other sessions: %w", err)
	}
	return nil
}
