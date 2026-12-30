package ticket

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/NganjukBersatu/customer-service/backend/internal/auth"
	"github.com/NganjukBersatu/customer-service/backend/internal/ticket/ticketdb"
)

type Item struct {
	ID             string    `json:"id"`
	TicketNumber   string    `json:"ticket_number"`
	Title          string    `json:"title"`
	ProductName    string    `json:"product_name"`
	Priority       string    `json:"priority"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	Flag           string    `json:"flag"`
	LastActivityAt time.Time `json:"last_activity_at"`
	Total          int64     `json:"-"`
}

type Reply struct {
	ID         string    `json:"id"`
	Author     string    `json:"author"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	IsFollowUp bool      `json:"is_follow_up"`
	CSName     string    `json:"cs_name"`
}

type Attachment struct {
	ID          string `json:"id"`
	ContentType string `json:"content_type"`
	SizeBytes   int32  `json:"size_bytes"`
	ReplyID     string `json:"reply_id"`
}

type listInput struct {
	History   bool   `query:"history"`
	Attention bool   `query:"attention"`
	Status    string `query:"status"`
	Product   string `query:"product"`
	Search    string `query:"search" maxLength:"150"`
	After     string `query:"after" format:"uuid"`
	Limit     int32  `query:"limit" default:"10" minimum:"1" maximum:"100"`
}

type listOutput struct {
	Body struct {
		Items      []Item `json:"items"`
		NextCursor string `json:"next_cursor"`
		Total      int64  `json:"total"`
	}
}

type productsOutput struct {
	Body struct {
		Items []string `json:"items"`
	}
}

type idInput struct {
	ID string `path:"id" format:"uuid"`
}

type attachmentInput struct {
	ID           string `path:"id" format:"uuid"`
	AttachmentID string `path:"attachment_id" format:"uuid"`
}

type detailOutput struct {
	Body struct {
		Item
		Category     string       `json:"category"`
		Description  string       `json:"description"`
		Replies      []Reply      `json:"replies"`
		Attachments  []Attachment `json:"attachments"`
		Version      string       `json:"version"`
		ReporterName string       `json:"reporter_name"`
		ReporterID   string       `json:"reporter_id"`
	}
}

type followUpInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Status   string    `json:"status" enum:"waiting,in_progress,reopened,resolved,rejected"`
		Priority string    `json:"priority" enum:"urgent,medium,low"`
		Version  string    `json:"version" minLength:"1"`
		Reply    string    `json:"reply" maxLength:"5000"`
		Announce *Announce `json:"announce,omitempty"`
	}
}

// Register mendaftarkan rute aduan; login belum dipasang.
func Register(api huma.API, s *Service, logger *slog.Logger) {
	fail := func(err error) error {
		switch {
		case errors.Is(err, errClosed):
			return huma.Error409Conflict("Aduan sudah ditutup")
		case errors.Is(err, errStale):
			return huma.Error409Conflict("Aduan sudah berubah.")
		case errors.Is(err, errNotFound):
			return huma.Error404NotFound("Aduan tidak ditemukan.")
		case errors.Is(err, errReplyRequired):
			return huma.NewError(http.StatusBadRequest, "Tulis tanggapan dulu.")
		case errors.Is(err, errTitleRequired):
			return huma.NewError(http.StatusBadRequest, "Judul pengumuman wajib diisi.")

		}
		logger.Error("ticket request failed", "error", err)
		return huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
	}

	registerBulk(api, s, logger)

	huma.Get(api, "/v1/tickets", func(ctx context.Context, in *listInput) (*listOutput, error) {
		rows, next, err := s.list(ctx, ticketdb.ListTicketsParams{
			History: in.History, Status: in.Status, Product: in.Product,
			Attention: in.Attention,
			Search:    in.Search, After: in.After, PageLimit: in.Limit,
		})
		if err != nil {
			return nil, fail(err)
		}
		out := &listOutput{}
		out.Body.NextCursor = next
		if len(rows) > 0 {
			out.Body.Total = rows[0].Total
		}
		out.Body.Items = make([]Item, 0, len(rows))
		for _, r := range rows {
			out.Body.Items = append(out.Body.Items, Item(r))
		}
		return out, nil
	})

	huma.Get(api, "/v1/products/names", func(ctx context.Context, _ *struct{}) (*productsOutput, error) {
		names, err := s.products(ctx)
		if err != nil {
			return nil, fail(err)
		}
		out := &productsOutput{}
		out.Body.Items = names
		return out, nil
	})

	huma.Get(api, "/v1/tickets/{id}", func(ctx context.Context, in *idInput) (*detailOutput, error) {
		row, replies, err := s.get(ctx, in.ID)
		if err != nil {
			return nil, fail(err)
		}
		files, err := s.attachments(ctx, in.ID)
		if err != nil {
			return nil, fail(err)
		}
		out := &detailOutput{}
		out.Body.Item = Item{
			ID: row.ID, TicketNumber: row.TicketNumber, Title: row.Title, ProductName: row.ProductName,
			Priority: row.Priority, Status: row.Status, CreatedAt: row.CreatedAt, LastActivityAt: row.CreatedAt,
		}
		out.Body.Category, out.Body.Description = row.Category, row.Description
		out.Body.Version = row.Version
		out.Body.ReporterName, out.Body.ReporterID = row.ReporterName, row.ReporterID
		out.Body.Replies = make([]Reply, 0, len(replies))
		for _, r := range replies {
			out.Body.Replies = append(out.Body.Replies, Reply{
				ID: r.ID, Author: r.Author, Body: r.Body, CreatedAt: r.CreatedAt, IsFollowUp: r.IsFollowUp,
				CSName: r.CsName,
			})
		}
		out.Body.Attachments = make([]Attachment, 0, len(files))
		for _, f := range files {
			out.Body.Attachments = append(out.Body.Attachments, Attachment{
				ID: f.ID, ContentType: f.ContentType, SizeBytes: f.SizeBytes, ReplyID: f.ReplyID,
			})
		}
		return out, nil
	})

	// Mengirim isi gambar lampiran. Jenis isi berasal dari database, bukan dari nama berkas.
	huma.Get(api, "/v1/tickets/{id}/attachments/{attachment_id}", func(ctx context.Context, in *attachmentInput) (*huma.StreamResponse, error) {
		data, contentType, err := s.attachmentFile(ctx, in.ID, in.AttachmentID)
		if err != nil {
			return nil, fail(err)
		}
		return &huma.StreamResponse{
			Body: func(hctx huma.Context) {
				hctx.SetHeader("Content-Type", contentType)
				hctx.SetHeader("Content-Length", strconv.Itoa(len(data)))
				hctx.SetHeader("Cache-Control", "private, max-age=86400")
				hctx.SetHeader("X-Content-Type-Options", "nosniff")
				_, _ = hctx.BodyWriter().Write(data)
			},
		}, nil
	})

	huma.Patch(api, "/v1/tickets/{id}", func(ctx context.Context, in *followUpInput) (*struct{}, error) {
		user, ok := auth.UserFromContext(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}
		err := s.followUp(ctx, user.ID, ticketdb.UpdateTicketParams{
			ID: in.ID, Status: in.Body.Status, Reply: in.Body.Reply, Version: in.Body.Version, Priority: in.Body.Priority,
		}, in.Body.Announce)
		if err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})
}
