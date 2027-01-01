package help

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

const (
	maxTokenAge   = 5 * time.Minute
	clientSession = 12 * time.Hour
)

var errBadToken = errors.New("token tidak sah")

// claims adalah isi "kartu pengenal" yang ditandatangani server produk.
type claims struct {
	Product string `json:"product"`
	UserID  string `json:"sub"`
	Name    string `json:"name,omitempty"`
	Expires int64  `json:"exp"`
}

func sign(secret []byte, payload string) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(payload))
	return m.Sum(nil)
}

// Bentuk token: base64url(isi JSON) + "." + base64url(HMAC-SHA256).
func signToken(secret []byte, c claims) (string, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	return payload + "." + base64.RawURLEncoding.EncodeToString(sign(secret, payload)), nil
}

func verifyToken(secret []byte, token, product string, now time.Time) (claims, error) {
	var c claims
	payload, sig, ok := strings.Cut(token, ".")
	if !ok {
		return c, errBadToken
	}
	got, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil || !hmac.Equal(got, sign(secret, payload)) {
		return c, errBadToken
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil || json.Unmarshal(raw, &c) != nil {
		return c, errBadToken
	}
	exp := time.Unix(c.Expires, 0)
	n := utf8.RuneCountInString(c.UserID)
	if c.Product != product || n < 1 || n > 100 ||
		!exp.After(now) || exp.After(now.Add(maxTokenAge)) {
		return c, errBadToken
	}
	return c, nil
}

// secretCipher memakai CLIENT_SECRET_KEY (32 byte, base64) untuk mengunci rahasia produk.
func secretCipher() (cipher.AEAD, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("CLIENT_SECRET_KEY")))
	if err != nil || len(key) != 32 {
		return nil, errors.New("CLIENT_SECRET_KEY harus 32 byte dalam base64")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func (s *Store) productSecret(ctx context.Context, code string) ([]byte, error) {
	var sealed []byte
	err := s.db.QueryRow(ctx,
		`SELECT client_secret FROM products
		 WHERE code = $1 AND deleted_at IS NULL`, code,
	).Scan(&sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errProductNotFound
	}
	if err != nil || sealed == nil {
		return nil, err
	}
	gcm, err := secretCipher()
	if err != nil {
		return nil, err
	}
	return gcm.Open(nil, nil, sealed, []byte(code))
}

// IssueTestToken hanya untuk uji lokal, sebagai pengganti server produk.
// Rahasia produk dibuat otomatis bila belum ada.
func (s *Store) IssueTestToken(ctx context.Context, code, userID, name string) (string, error) {
	secret, err := s.productSecret(ctx, code)
	if err != nil {
		return "", err
	}
	if secret == nil {
		gcm, err := secretCipher()
		if err != nil {
			return "", err
		}
		secret = make([]byte, 32)
		rand.Read(secret)
		var got string
		err = s.db.QueryRow(ctx,
			`UPDATE products SET client_secret = $2 WHERE code = $1 RETURNING code`,
			code, gcm.Seal(nil, nil, secret, []byte(code)),
		).Scan(&got)
		if err != nil {
			return "", err
		}
	}
	return signToken(secret, claims{
		Product: code, UserID: userID, Name: name,
		Expires: time.Now().Add(maxTokenAge - time.Second).Unix(),
	})
}

func (s *Store) createClientSession(ctx context.Context, c claims) (string, error) {
	token := rand.Text()
	sum := sha256.Sum256([]byte(token))
	var got string
	err := s.db.QueryRow(ctx,
		`INSERT INTO client_sessions (token_hash, product_id, reporter_id, reporter_name, expires_at)
		 SELECT $1, id, $3, NULLIF($4::text, ''), $5 FROM products WHERE code = $2
		 RETURNING token_hash`,
		hex.EncodeToString(sum[:]), c.Product, c.UserID, c.Name, time.Now().Add(clientSession),
	).Scan(&got)
	return token, err
}

// endClientSession mencabut sesi yang tersimpan di cookie browser. Aman dipanggil tanpa sesi.
func (s *Store) endClientSession(ctx context.Context, code, token string) error {
	if token == "" {
		return nil
	}
	sum := sha256.Sum256([]byte(token))
	var n int
	return s.db.QueryRow(ctx,
		`WITH d AS (
		   DELETE FROM client_sessions cs USING products p
		   WHERE p.id = cs.product_id AND p.code = $2 AND cs.token_hash = $1 RETURNING 1
		 ) SELECT count(*) FROM d`, hex.EncodeToString(sum[:]), code,
	).Scan(&n)
}

// sessionCookie membuat cookie sesi pelapor. maxAge negatif menghapusnya dari browser.
func sessionCookie(code, value string, maxAge int) http.Cookie {
	secure, err := strconv.ParseBool(os.Getenv("COOKIE_SECURE"))
	return http.Cookie{
		Name: "bantuan_" + code, Value: value, Path: "/v1/help/" + code,
		MaxAge: maxAge, HttpOnly: true,
		Secure: err != nil || secure, SameSite: http.SameSiteLaxMode,
	}
}

// previousSession membaca cookie sesi yang sedang dipakai browser; nama cookie bergantung pada kode produk.
type previousSession struct{ token string }

// Resolve dipanggil huma sebelum handler.
func (p *previousSession) Resolve(ctx huma.Context) []error {
	if c, err := huma.ReadCookie(ctx, "bantuan_"+ctx.Param("code")); err == nil {
		p.token = c.Value
	}
	return nil
}

type sessionInput struct {
	previousSession
	Code string `path:"code"`
	Body struct {
		Token string `json:"token" maxLength:"2048"`
	}
}

type endSessionInput struct {
	previousSession
	Code string `path:"code"`
}
type sessionOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

type currentSessionOutput struct {
	Body struct {
		Reporter string `json:"reporter"`
	}
}

// currentSession memberi tahu halaman untuk pelapor siapa ia dibuka.
func (h *handler) currentSession(ctx context.Context, in *endSessionInput) (*currentSessionOutput, error) {
	r, ok := h.store.sessionReporter(ctx, in.Code, in.token)
	if !ok {
		return nil, huma.Error401Unauthorized("Buka Bantuan lewat aplikasi Anda.")
	}
	out := &currentSessionOutput{}
	out.Body.Reporter = r.ID
	return out, nil
}

func (h *handler) registerSession(api huma.API, tags []string) {
	huma.Register(api, huma.Operation{
		OperationID: "help-get-session", Method: http.MethodGet, Path: "/v1/help/{code}/session",
		Summary: "Pelapor sesi yang sedang dipakai", Tags: tags,
	}, h.currentSession)

	huma.Register(api, huma.Operation{
		OperationID: "help-create-session", Method: http.MethodPost, Path: "/v1/help/{code}/session",
		Summary: "Tukar token produk dengan sesi pelapor", Tags: tags,
		DefaultStatus: http.StatusNoContent,
	}, h.createSession)

	huma.Register(api, huma.Operation{
		OperationID: "help-end-session", Method: http.MethodDelete, Path: "/v1/help/{code}/session",
		Summary: "Akhiri sesi pelapor", Tags: tags,
		DefaultStatus: http.StatusNoContent,
	}, h.endSession)
}

func (h *handler) endSession(ctx context.Context, in *endSessionInput) (*sessionOutput, error) {
	if err := h.store.endClientSession(ctx, in.Code, in.token); err != nil {
		return nil, h.fail(ctx, err)
	}
	return &sessionOutput{SetCookie: sessionCookie(in.Code, "", -1)}, nil
}

func (h *handler) createSession(ctx context.Context, in *sessionInput) (*sessionOutput, error) {
	// Membawa token berarti ada yang masuk lagi: sesi lama di browser ini dicabut dulu, sah atau tidak tokennya,
	// supaya pengguna berikutnya di perangkat yang sama tidak pernah memakai sesi orang sebelumnya.
	if err := h.store.endClientSession(ctx, in.Code, in.token); err != nil {
		return nil, h.fail(ctx, err)
	}
	secret, err := h.store.productSecret(ctx, in.Code)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	c, err := verifyToken(secret, in.Body.Token, in.Code, time.Now())
	if secret == nil || err != nil {
		expired := sessionCookie(in.Code, "", -1)
		return nil, huma.ErrorWithHeaders(
			huma.Error401Unauthorized("Tautan Bantuan tidak sah atau sudah kedaluwarsa."),
			http.Header{"Set-Cookie": {expired.String()}},
		)
	}
	token, err := h.store.createClientSession(ctx, c)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &sessionOutput{SetCookie: sessionCookie(in.Code, token, int(clientSession.Seconds()))}, nil
}
