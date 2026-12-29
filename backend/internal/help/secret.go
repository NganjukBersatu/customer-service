package help

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

// RotateSecret membuat rahasia baru untuk satu produk dan mencabut semua sesi pelapornya.
func (s *Store) RotateSecret(ctx context.Context, id string) (string, error) {
	var code string
	err := s.db.QueryRow(ctx,
		`SELECT code FROM products WHERE id = $1::uuid AND deleted_at IS NULL`, id,
	).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errProductNotFound
	}
	if err != nil {
		return "", err
	}
	gcm, err := secretCipher()
	if err != nil {
		return "", err
	}
	secret := rand.Text() + rand.Text() // 52 karakter acak
	var got string
	err = s.db.QueryRow(ctx,
		`WITH p AS (
		   UPDATE products SET client_secret = $2, updated_at = now()
		   WHERE id = $1::uuid RETURNING id
		 ), d AS (
		   DELETE FROM client_sessions WHERE product_id IN (SELECT id FROM p)
		 ) SELECT id::text FROM p`,
		id, gcm.Seal(nil, nil, []byte(secret), []byte(code)),
	).Scan(&got)
	return secret, err
}

type secretInput struct {
	ID string `path:"id" format:"uuid"`
}

type secretOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		Secret string `json:"secret"`
	}
}

// Rute /v1/cs/ tidak ada di daftar publik, jadi wajib login CS.
func (h *handler) registerSecret(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "rotate-product-secret", Method: http.MethodPost, Path: "/v1/cs/products/{id}/secret",
		Summary: "Buat rahasia sambungan baru", Tags: []string{"Produk"},
	}, h.rotateSecret)
}

func (h *handler) rotateSecret(ctx context.Context, in *secretInput) (*secretOutput, error) {
	secret, err := h.store.RotateSecret(ctx, in.ID)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	out := &secretOutput{CacheControl: "no-store"}
	out.Body.Secret = secret
	return out, nil
}
