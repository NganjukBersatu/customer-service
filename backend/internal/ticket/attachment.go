package ticket

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"

	"github.com/NganjukBersatu/customer-service/backend/internal/ticket/ticketdb"
)

// uploadDir harus sama dengan folder yang dipakai paket help saat menyimpan gambar (UPLOAD_DIR di .env).
func uploadDir() string {
	if dir := os.Getenv("UPLOAD_DIR"); dir != "" {
		return dir
	}
	return "uploads"
}

func (s *Service) attachments(ctx context.Context, ticketID string) ([]ticketdb.ListAttachmentsRow, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	rows, err := ticketdb.New(s.pool).ListAttachments(ctx, ticketID)
	if err != nil {
		return nil, fmt.Errorf("list attachments: %w", err)
	}
	return rows, nil
}

// attachmentFile membaca isi gambar; lampiran harus milik aduan yang diminta.
func (s *Service) attachmentFile(ctx context.Context, ticketID, attachmentID string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	row, err := ticketdb.New(s.pool).GetAttachment(ctx, ticketdb.GetAttachmentParams{
		ID: attachmentID, TicketID: ticketID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", errNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("get attachment: %w", err)
	}

	data, err := os.ReadFile(filepath.Join(uploadDir(), filepath.Base(row.StorageKey)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", errNotFound
	}
	if err != nil {
		return nil, "", fmt.Errorf("read attachment file: %w", err)
	}
	return data, row.ContentType, nil
}
