package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// New membuat API Huma di atas ServeMux dengan bentuk error milik proyek.
func New(mux *http.ServeMux) huma.API {
	huma.NewError = newError

	cfg := huma.DefaultConfig("Customer Service API", "1.0.0")
	cfg.Transformers = append(cfg.Transformers, withRequestID)

	return humago.New(mux, cfg)
}

type pingOutput struct {
	Body struct {
		Status string `json:"status"`
	}
}

// RegisterPing mendaftarkan rute cek hidup server.
func RegisterPing(api huma.API) {
	huma.Get(api, "/v1/ping", func(_ context.Context, _ *struct{}) (*pingOutput, error) {
		out := &pingOutput{}
		out.Body.Status = "ok"
		return out, nil
	})
}
