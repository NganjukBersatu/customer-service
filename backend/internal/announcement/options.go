package announcement

import (
    "context"
    "errors"
    "log/slog"
    "net/http"
    "strings"

    "github.com/danielgtaylor/huma/v2"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
)

// Option adalah pilihan dropdown yang diatur CS. Base menentukan perilakunya.
type Option struct {
    ID    string `json:"id"`
    Field string `json:"field"`
    Base  string `json:"base"`
    Label string `json:"label"`
}

type optionListOutput struct {
    Body struct {
        Items []Option `json:"items"`
    }
}

type createOptionInput struct {
    Body struct {
        Field string `json:"field" enum:"type,level"`
        Base  string `json:"base" enum:"gangguan,update,partial,down"`
        Label string `json:"label" minLength:"1" maxLength:"40"`
    }
}

type optionIDInput struct {
    ID string `path:"id" format:"uuid"`
}

type renameOptionInput struct {
    ID   string `path:"id" format:"uuid"`
    Body struct {
        Label string `json:"label" minLength:"1" maxLength:"40"`
    }
}

func registerOptions(api huma.API, s *Store, logger *slog.Logger) {
    serverError := func(err error) error {
        logger.Error("announcement option request failed", "error", err)
        return huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
    }
    const path = "/v1/cs/announcement-options"

    huma.Get(api, path, func(ctx context.Context, _ *struct{}) (*optionListOutput, error) {
        rows, err := s.db.Query(ctx,
            `SELECT id::text, field, base, label FROM announcement_options ORDER BY id`)
        if err != nil {
            return nil, serverError(err)
        }
        items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Option])
        if err != nil {
            return nil, serverError(err)
        }
        out := &optionListOutput{}
        out.Body.Items = append([]Option{}, items...)
        return out, nil
    })

    huma.Register(api, huma.Operation{
        OperationID: "create-announcement-option", Method: http.MethodPost,
        Path: path, DefaultStatus: http.StatusNoContent,
    }, func(ctx context.Context, in *createOptionInput) (*struct{}, error) {
        label := strings.TrimSpace(in.Body.Label)
        if label == "" {
            return nil, huma.Error422UnprocessableEntity("Nama pilihan tidak boleh kosong.")
        }
        _, err := s.db.Exec(ctx,
            `INSERT INTO announcement_options (field, base, label) VALUES ($1, $2, $3)`,
            in.Body.Field, in.Body.Base, label)
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return nil, huma.Error409Conflict("Pilihan dengan nama itu sudah ada.")
        }
        if errors.As(err, &pgErr) && pgErr.Code == "23514" {
            return nil, huma.Error422UnprocessableEntity("Jenis pilihan tidak cocok.")
        }
        if err != nil {
            return nil, serverError(err)
        }
        return nil, nil
    })

    huma.Patch(api, path+"/{id}", func(ctx context.Context, in *renameOptionInput) (*struct{}, error) {
        label := strings.TrimSpace(in.Body.Label)
        if label == "" {
            return nil, huma.Error422UnprocessableEntity("Nama pilihan tidak boleh kosong.")
        }
        tag, err := s.db.Exec(ctx,
            `UPDATE announcement_options SET label = $2 WHERE id = $1::uuid`, in.ID, label)
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) && pgErr.Code == "23505" {
            return nil, huma.Error409Conflict("Pilihan dengan nama itu sudah ada.")
        }
        if err != nil {
            return nil, serverError(err)
        }
        if tag.RowsAffected() == 0 {
            return nil, huma.Error404NotFound("Pilihan tidak ditemukan.")
        }
        return nil, nil
    })

    // Aman dihapus: pengumuman lama menyimpan salinan namanya sendiri.
    // Satu pilihan terakhir di tiap kelompok ditahan supaya dropdown tidak kosong.
    huma.Delete(api, path+"/{id}", func(ctx context.Context, in *optionIDInput) (*struct{}, error) {
        tag, err := s.db.Exec(ctx, `
DELETE FROM announcement_options o
WHERE o.id = $1::uuid
  AND (SELECT count(*) FROM announcement_options x WHERE x.field = o.field) > 1`, in.ID)
        if err != nil {
            return nil, serverError(err)
        }
        if tag.RowsAffected() == 0 {
            return nil, huma.Error409Conflict("Sisakan minimal satu pilihan.")
        }
        return nil, nil
    })
}
