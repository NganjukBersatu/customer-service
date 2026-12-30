package help

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"

	"github.com/NganjukBersatu/customer-service/backend/internal/shared"
)

const (
	perPage        = 8
	titleMax       = 80
	descriptionMax = 1000
	maxImageBytes  = 10 << 20
)

var (
	categories = []string{"Bug", "Tampilan", "Fitur", "Akses", "Lainnya"}
	priorities = []string{"urgent", "medium", "low"}
	statuses   = []string{"waiting", "in_progress", "reopened", "resolved", "rejected", "closed"}
	idPattern  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

type handler struct {
	store     *Store
	logger    *slog.Logger
	uploadDir string
}

type productInput struct {
	Code string `path:"code"`
}
type productOutput struct{ Body HelpProduct }

type helpCreateBody struct {
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}
type createInput struct {
	Code string `path:"code"`
	Key  string `header:"Idempotency-Key"`
	Body helpCreateBody
}
type createOutput struct{ Body HelpCreated }

type listInput struct {
	Code    string `path:"code"`
	Status  string `query:"status"`
	Q       string `query:"q"`
	Page    int    `query:"page" default:"1" minimum:"1"`
	History bool   `query:"history"`
}
type HelpList struct {
	Items   []HelpTicket `json:"items"`
	Total   int          `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
}
type listOutput struct{ Body HelpList }

type closeInput struct {
	Code string `path:"code"`
	ID   string `path:"id"`
}
type closeOutput struct{ Body HelpTicket }

type reopenInput struct {
	Code string `path:"code"`
	ID   string `path:"id"`
	Body struct {
		Reason string `json:"reason"`
	}
}

type uploadForm struct {
	File huma.FormFile `form:"file" required:"true"`
}
type uploadInput struct {
	Code    string `path:"code"`
	ID      string `path:"id"`
	ReplyID string `query:"reply_id"`
	RawBody huma.MultipartFormFiles[uploadForm]
}
type HelpAttachment struct {
	ID string `json:"id"`
}
type uploadOutput struct{ Body HelpAttachment }

// Register memasang endpoint halaman Bantuan klien (tanpa login, dikunci kode produk).
func Register(api huma.API, store *Store, logger *slog.Logger) {
	h := &handler{store: store, logger: logger, uploadDir: shared.UploadDir()}
	tags := []string{"Bantuan"}

	// Harus sebelum pendaftaran rute.
	api.UseMiddleware(h.requireReporter(api))

	huma.Register(api, huma.Operation{
		OperationID: "help-get-product", Method: http.MethodGet, Path: "/v1/help/{code}",
		Summary: "Produk untuk halaman Bantuan", Tags: tags,
	}, h.getProduct)

	huma.Register(api, huma.Operation{
		OperationID: "help-create-ticket", Method: http.MethodPost, Path: "/v1/help/{code}/tickets",
		Summary: "Klien membuat aduan", Tags: tags, DefaultStatus: http.StatusCreated,
	}, h.createTicket)

	huma.Register(api, huma.Operation{
		OperationID: "help-list-tickets", Method: http.MethodGet, Path: "/v1/help/{code}/tickets",
		Summary: "Daftar aduan satu produk", Tags: tags,
	}, h.listTickets)

	huma.Register(api, huma.Operation{
		OperationID: "help-get-ticket", Method: http.MethodGet, Path: "/v1/help/{code}/tickets/{id}",
		Summary: "Detail satu aduan", Tags: tags,
	}, h.getTicket)

	huma.Register(api, huma.Operation{
		OperationID: "help-close-ticket", Method: http.MethodPost, Path: "/v1/help/{code}/tickets/{id}/close",
		Summary: "Klien menyelesaikan aduan", Tags: tags,
	}, h.closeTicket)

	huma.Register(api, huma.Operation{
		OperationID: "help-reopen-ticket", Method: http.MethodPost, Path: "/v1/help/{code}/tickets/{id}/reopen",
		Summary: "Klien menyatakan masalah belum selesai", Tags: tags,
	}, h.reopenTicket)

	huma.Register(api, huma.Operation{
		OperationID: "help-upload-attachment", Method: http.MethodPost, Path: "/v1/help/{code}/tickets/{id}/attachments",
		Summary: "Klien mengunggah gambar lampiran", Tags: tags,
		DefaultStatus: http.StatusCreated, MaxBodyBytes: maxImageBytes + 1<<20,
	}, h.uploadAttachment)

	h.registerSession(api, tags)

	h.registerReply(api, tags)

	h.registerSecret(api)

	h.registerNotifications(api, tags)

	h.registerPush(api, tags)

	h.registerFiles(api, tags)
}

func (h *handler) getProduct(ctx context.Context, in *productInput) (*productOutput, error) {
	p, err := h.store.Product(ctx, in.Code)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &productOutput{Body: p}, nil
}

func (h *handler) createTicket(ctx context.Context, in *createInput) (*createOutput, error) {
	n := newTicket{
		Code:        in.Code,
		Key:         strings.TrimSpace(in.Key),
		Category:    strings.TrimSpace(in.Body.Category),
		Title:       strings.TrimSpace(in.Body.Title),
		Description: strings.TrimSpace(in.Body.Description),
		Priority:    in.Body.Priority,
	}
	if msg := validate(n); msg != "" {
		return nil, huma.Error422UnprocessableEntity(msg)
	}
	created, err := h.store.Create(ctx, n)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &createOutput{Body: created}, nil
}

func (h *handler) listTickets(ctx context.Context, in *listInput) (*listOutput, error) {
	if in.Status != "" && !slices.Contains(statuses, in.Status) {
		return nil, huma.Error422UnprocessableEntity("Status tidak dikenal.")
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	q := strings.TrimSpace(in.Q)
	if r := []rune(q); len(r) > 100 {
		q = string(r[:100])
	}
	items, total, err := h.store.List(ctx, listParams{
		Code: in.Code, Status: in.Status, Query: q, Page: in.Page, PerPage: perPage, History: in.History,
	})
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &listOutput{Body: HelpList{Items: items, Total: total, Page: in.Page, PerPage: perPage}}, nil
}

func (h *handler) closeTicket(ctx context.Context, in *closeInput) (*closeOutput, error) {
	if !idPattern.MatchString(in.ID) {
		return nil, h.fail(ctx, errTicketNotFound)
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	t, err := h.store.Close(ctx, in.Code, in.ID)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &closeOutput{Body: t}, nil
}

func (h *handler) reopenTicket(ctx context.Context, in *reopenInput) (*detailOutput, error) {
	if !idPattern.MatchString(in.ID) {
		return nil, h.fail(ctx, errTicketNotFound)
	}
	reason := strings.TrimSpace(in.Body.Reason)
	if reason == "" || utf8.RuneCountInString(reason) > descriptionMax {
		return nil, huma.Error422UnprocessableEntity("Tulis alasannya, maksimal 1.000 karakter.")
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}
	if err := h.store.Reopen(ctx, in.Code, in.ID, reason); err != nil {
		return nil, h.fail(ctx, err)
	}
	d, err := h.store.Detail(ctx, in.Code, in.ID)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	return &detailOutput{Body: d}, nil
}

func (h *handler) uploadAttachment(ctx context.Context, in *uploadInput) (*uploadOutput, error) {
	if !idPattern.MatchString(in.ID) || (in.ReplyID != "" && !idPattern.MatchString(in.ReplyID)) {
		return nil, h.fail(ctx, errTicketNotFound)
	}
	if _, err := h.store.Product(ctx, in.Code); err != nil {
		return nil, h.fail(ctx, err)
	}

	file := in.RawBody.Data().File
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	if len(data) > maxImageBytes {
		return nil, huma.Error422UnprocessableEntity("Ukuran gambar maksimal 10 MB.")
	}
	contentType, ext, ok := imageType(data)
	if !ok {
		return nil, huma.Error422UnprocessableEntity("Hanya gambar JPG atau PNG yang diterima.")
	}

	data, err = sanitizeImage(data, contentType)
	if errors.Is(err, errBadImage) {
		return nil, huma.Error422UnprocessableEntity("Gambar rusak atau terlalu besar.")
	}
	if err != nil {
		return nil, h.fail(ctx, err)
	}

	key, err := saveFile(h.uploadDir, ext, data)
	if err != nil {
		return nil, h.fail(ctx, err)
	}
	id, err := h.store.AddAttachment(ctx, in.Code, in.ID, in.ReplyID, key, contentType, len(data))
	if err != nil {
		removeFile(h.uploadDir, key)
		return nil, h.fail(ctx, err)
	}
	return &uploadOutput{Body: HelpAttachment{ID: id}}, nil
}

func validate(n newTicket) string {
	switch {
	case n.Key == "" || utf8.RuneCountInString(n.Key) > 100:
		return "Permintaan tidak valid. Muat ulang halaman, lalu coba lagi."
	case !slices.Contains(categories, n.Category):
		return "Pilih kategori masalah."
	case n.Title == "" || utf8.RuneCountInString(n.Title) > titleMax:
		return "Tulis judul singkat masalahnya, maksimal 80 karakter."
	case n.Description == "" || utf8.RuneCountInString(n.Description) > descriptionMax:
		return "Jelaskan masalahnya, maksimal 1.000 karakter."
	case !slices.Contains(priorities, n.Priority):
		return "Pilih prioritas masalah ini."
	}
	return ""
}

// fail mengubah error internal menjadi pesan yang aman dan jelas untuk klien.
func (h *handler) fail(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, errProductNotFound):
		return huma.Error404NotFound("Tautan Bantuan ini tidak dikenali atau sudah tidak aktif.")
	case errors.Is(err, errProductInactive):
		return huma.Error403Forbidden("Produk ini sedang tidak menerima aduan baru.")
	case errors.Is(err, errTicketNotFound):
		return huma.Error404NotFound("Aduan tidak ditemukan.")
	case errors.Is(err, errTicketClosed):
		return huma.Error409Conflict("Aduan ini sudah ditutup.")
	case errors.Is(err, errTicketNotFixed):
		return huma.Error409Conflict("Aduan baru bisa diselesaikan setelah CS menandai masalahnya sudah diperbaiki.")
	case errors.Is(err, errCannotReopen):
		return huma.Error409Conflict("Aduan ini belum ditandai selesai oleh CS.")
	case errors.Is(err, errKeyReused):
		return huma.Error409Conflict("Aduan sebelumnya sudah terkirim. Cek Daftar aduan sebelum mengirim lagi.")
	case errors.Is(err, errTooManyFiles):
		return huma.Error422UnprocessableEntity("Batas jumlah foto sudah tercapai.")
	}
	h.logger.ErrorContext(ctx, "help: permintaan gagal", "error", err)
	return huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
}
