package help

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
)

type HelpImage struct {
	ID          string  `json:"id"`
	ContentType string  `json:"content_type"`
	ReplyID     *string `json:"reply_id,omitempty"`
}

// images mengambil daftar gambar satu aduan.
func (s *Store) images(ctx context.Context, ticketID string) ([]HelpImage, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id::text, content_type, reply_id::text FROM attachments
		 WHERE ticket_id = $1::uuid AND deleted_at IS NULL
		 ORDER BY created_at, id`, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []HelpImage{}
	for rows.Next() {
		var im HelpImage
		if err := rows.Scan(&im.ID, &im.ContentType, &im.ReplyID); err != nil {
			return nil, err
		}
		out = append(out, im)
	}
	return out, rows.Err()
}

// attachmentFile mencari nama file gambar, hanya kalau aduannya milik produk dengan kode itu.
func (s *Store) attachmentFile(ctx context.Context, code, ticketID, attID string) (key, contentType string, err error) {
	err = s.db.QueryRow(ctx,
		`SELECT a.storage_key, a.content_type
		 FROM attachments a
		 JOIN tickets t ON t.id = a.ticket_id
		 JOIN products p ON p.id = t.product_id
		 WHERE a.id = $3::uuid AND t.id = $2::uuid AND p.code = $1
		   AND a.deleted_at IS NULL AND t.deleted_at IS NULL AND t.reporter_id = $4`,
		code, ticketID, attID, reporterFrom(ctx).ID,
	).Scan(&key, &contentType)
	return key, contentType, err
}

type fileInput struct {
	Code  string `path:"code"`
	ID    string `path:"id"`
	AttID string `path:"attId"`
}

type fileOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Nosniff      string `header:"X-Content-Type-Options"`
	Body         []byte
}

func (h *handler) registerFiles(api huma.API, tags []string) {
	huma.Register(api, huma.Operation{
		OperationID: "help-get-attachment", Method: http.MethodGet,
		Path:    "/v1/help/{code}/tickets/{id}/attachments/{attId}",
		Summary: "Ambil satu gambar lampiran", Tags: tags,
	}, h.getAttachment)
}

func (h *handler) getAttachment(ctx context.Context, in *fileInput) (*fileOutput, error) {
	notFound := huma.Error404NotFound("Gambar tidak ditemukan.")
	if !idPattern.MatchString(in.ID) || !idPattern.MatchString(in.AttID) {
		return nil, notFound
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	key, contentType, err := h.store.attachmentFile(ctx, in.Code, in.ID, in.AttID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, notFound
	}
	if err != nil {
		return nil, h.fail(ctx, err)
	}

	// filepath.Base mencegah nama file menunjuk keluar dari folder uploads.
	data, err := os.ReadFile(filepath.Join(h.uploadDir, filepath.Base(key)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, notFound
	}
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &fileOutput{
		ContentType:  contentType,
		CacheControl: "private, max-age=3600",
		Nosniff:      "nosniff",
		Body:         data,
	}, nil
}
