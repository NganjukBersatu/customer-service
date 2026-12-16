package product

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type ListBody struct {
	Products []Product `json:"products"`
}

type listOutput struct{ Body ListBody }
type productOutput struct{ Body Product }
type connectionOutput struct{ Body Connection }

type createInput struct {
	Body struct {
		Name string `json:"name" minLength:"1" maxLength:"100"`
	}
}

type updateInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Name   *string `json:"name,omitempty" minLength:"1" maxLength:"100"`
		Active *bool   `json:"active,omitempty"`
	}
}

type connectionInput struct {
	Code string `path:"code" maxLength:"50"`
}

func cleanName(s string) string { return strings.Join(strings.Fields(s), " ") }

func fail(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return huma.Error404NotFound("Produk tidak ditemukan.")
	case errors.Is(err, ErrNameTaken):
		return huma.Error409Conflict("Nama produk ini sudah dipakai.")
	}
	slog.ErrorContext(ctx, "product request failed", "error", err)
	return huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
}

// Register memasang semua endpoint produk.
// TODO login: pasang middleware login mentor pada route /v1/cs/* (jangan pada /v1/products/*).
func Register(api huma.API, s *Store) {
	huma.Register(api, huma.Operation{
		OperationID: "list-products",
		Method:      http.MethodGet,
		Path:        "/v1/cs/products",
		Summary:     "Daftar produk beserta jumlah aduan",
		Tags:        []string{"Produk"},
	}, func(ctx context.Context, _ *struct{}) (*listOutput, error) {
		items, err := s.List(ctx)
		if err != nil {
			return nil, fail(ctx, err)
		}
		return &listOutput{Body: ListBody{Products: items}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "create-product",
		Method:        http.MethodPost,
		Path:          "/v1/cs/products",
		Summary:       "Tambah produk (kode dibuat otomatis)",
		Tags:          []string{"Produk"},
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, in *createInput) (*productOutput, error) {
		name := cleanName(in.Body.Name)
		if name == "" {
			return nil, huma.Error422UnprocessableEntity("Nama produk tidak boleh kosong.")
		}
		p, err := s.Create(ctx, name)
		if err != nil {
			return nil, fail(ctx, err)
		}
		return &productOutput{Body: p}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "update-product",
		Method:      http.MethodPatch,
		Path:        "/v1/cs/products/{id}",
		Summary:     "Ubah nama atau putus/sambungkan produk",
		Tags:        []string{"Produk"},
	}, func(ctx context.Context, in *updateInput) (*productOutput, error) {
		var name *string
		if in.Body.Name != nil {
			n := cleanName(*in.Body.Name)
			if n == "" {
				return nil, huma.Error422UnprocessableEntity("Nama produk tidak boleh kosong.")
			}
			name = &n
		}
		if name == nil && in.Body.Active == nil {
			return nil, huma.Error422UnprocessableEntity("Tidak ada yang diubah.")
		}
		p, err := s.Update(ctx, in.ID, name, in.Body.Active)
		if err != nil {
			return nil, fail(ctx, err)
		}
		return &productOutput{Body: p}, nil
	})

	// Publik, tanpa login: dipakai halaman Bantuan di produk klien.
	huma.Register(api, huma.Operation{
		OperationID: "check-product-connection",
		Method:      http.MethodGet,
		Path:        "/v1/products/{code}/connection",
		Summary:     "Cek apakah produk masih terhubung ke web CS",
		Tags:        []string{"Produk"},
	}, func(ctx context.Context, in *connectionInput) (*connectionOutput, error) {
		c, err := s.Connection(ctx, in.Code)
		if err != nil {
			return nil, fail(ctx, err)
		}
		return &connectionOutput{Body: c}, nil
	})
}