package announcement

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

type publicStatusInput struct {
	Product string `path:"product" maxLength:"150"`
}
type publicStatusOutput struct {
	Body struct {
		Product       PublicProduct  `json:"product"`
		Announcements []Announcement `json:"announcements"`
	}
}

type announcementListOutput struct {
	Body struct {
		Items []AdminAnnouncement `json:"items"`
	}
}

type AnnouncementContent struct {
	Level string `json:"level,omitempty" enum:"partial,down"`
	Title string `json:"title" minLength:"1" maxLength:"150"`
	Body  string `json:"body" maxLength:"2000"`
	LevelLabel string `json:"level_label,omitempty" maxLength:"40"`
}

type createAnnouncementInput struct {
	Body struct {
		AnnouncementContent
		ProductID string `json:"product_id,omitempty" format:"uuid"`
		Type      string `json:"type" enum:"gangguan,update"`
		TypeLabel string `json:"type_label,omitempty" maxLength:"40"`
	}
}

type announcementIDInput struct {
	ID string `path:"id" format:"uuid"`
}
type updateAnnouncementInput struct {
	ID   string `path:"id" format:"uuid"`
	Body AnnouncementContent
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Register memasang rute publik (/v1/public/) dan rute mentor (/v1/cs/, wajib login).
func Register(api huma.API, s *Store, logger *slog.Logger) {
	fail := func(err error) error {
		switch {
		case errors.Is(err, errProductNotFound):
			return huma.Error404NotFound("Produk tidak ditemukan.")
		case errors.Is(err, errNotFound):
			return huma.Error404NotFound("Pengumuman tidak ditemukan.")
		}
		logger.Error("announcement request failed", "error", err)
		return huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
	}
	cleanTitle := func(title string) (string, error) {
		title = strings.TrimSpace(title)
		if title == "" {
			return "", huma.Error422UnprocessableEntity("Judul tidak boleh kosong.")
		}
		return title, nil
	}

	registerOptions(api, s, logger)

	huma.Get(api, "/v1/public/status/{product}", func(ctx context.Context, in *publicStatusInput) (*publicStatusOutput, error) {
		p, items, err := s.Public(ctx, in.Product)
		if err != nil {
			return nil, fail(err)
		}
		out := &publicStatusOutput{}
		out.Body.Product, out.Body.Announcements = p, items
		return out, nil
	})

	huma.Get(api, "/v1/cs/announcements", func(ctx context.Context, _ *struct{}) (*announcementListOutput, error) {
		items, err := s.List(ctx)
		if err != nil {
			return nil, fail(err)
		}
		out := &announcementListOutput{}
		out.Body.Items = items
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "create-announcement", Method: http.MethodPost,
		Path: "/v1/cs/announcements", DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, in *createAnnouncementInput) (*struct{}, error) {
		b := in.Body
		title, err := cleanTitle(b.Title)
		if err != nil {
			return nil, err
		}
		if b.Type == "update" {
			b.Level, b.LevelLabel = "", ""
		} else if b.Level == "" {
			return nil, huma.Error422UnprocessableEntity("Pilih tingkat gangguan.")
		}
		if err := s.Create(ctx, b.ProductID, b.Type, optional(b.Level), title, strings.TrimSpace(b.Body), b.TypeLabel, b.LevelLabel); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	huma.Patch(api, "/v1/cs/announcements/{id}", func(ctx context.Context, in *updateAnnouncementInput) (*struct{}, error) {
		title, err := cleanTitle(in.Body.Title)
		if err != nil {
			return nil, err
		}
		if err := s.Update(ctx, in.ID, optional(in.Body.Level), title, strings.TrimSpace(in.Body.Body), in.Body.LevelLabel); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	huma.Post(api, "/v1/cs/announcements/{id}/resolve", func(ctx context.Context, in *announcementIDInput) (*struct{}, error) {
		if err := s.Resolve(ctx, in.ID); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})

	huma.Delete(api, "/v1/cs/announcements/{id}", func(ctx context.Context, in *announcementIDInput) (*struct{}, error) {
		if err := s.Delete(ctx, in.ID); err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})
}
