package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/NganjukBersatu/customer-service/backend/internal/httpapi"
)

type updateUsernameInput struct {
	Body struct {
		Username string `json:"username" minLength:"1" maxLength:"50"`
	}
}

type changePasswordInput struct {
	Authorization string `header:"Authorization"`
	Body          struct {
		CurrentPassword string `json:"current_password" minLength:"1" maxLength:"128"`
		NewPassword     string `json:"new_password" minLength:"8" maxLength:"128"`
	}
}

// registerProfile memasang rute ubah username dan kata sandi.
// Dipanggil dari Register, jadi otomatis dilindungi middleware login.
func registerProfile(api huma.API, s *Service, logger *slog.Logger) {
	limiter := newIPLimiter(6*time.Second, 10)

	huma.Patch(api, "/v1/auth/me", func(ctx context.Context, in *updateUsernameInput) (*meOutput, error) {
		user, found := UserFromContext(ctx)
		if !found {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}

		updated, err := s.updateUsername(ctx, user.ID, in.Body.Username)
		switch {
		case err == nil:
		case errors.Is(err, ErrUsernameLength):
			return nil, huma.Error422UnprocessableEntity("Username harus 1 sampai 50 karakter.")
		case errors.Is(err, errUsernameTaken):
			return nil, httpapi.NewCodedError(http.StatusConflict, "username_taken", "Username sudah dipakai.")
		default:
			logger.Error("update username failed", "error", err)
			return nil, huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
		}

		out := &meOutput{}
		out.Body.User = UserBody{ID: updated.ID, Username: updated.Username}
		return out, nil
	})

	huma.Post(api, "/v1/auth/me:changePassword", func(ctx context.Context, in *changePasswordInput) (*struct{}, error) {
		user, found := UserFromContext(ctx)
		if !found {
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		}
		if allowed, wait := limiter.allow(user.ID); !allowed {
			return nil, tooManyAttempts(wait)
		}

		err := s.changePassword(ctx, user.ID, bearer(in.Authorization), in.Body.CurrentPassword, in.Body.NewPassword)
		switch {
		case err == nil:
			return nil, nil
		case errors.Is(err, errWrongPassword):
			return nil, httpapi.NewCodedError(http.StatusBadRequest, "invalid_current_password", "Password lama salah.")
		case errors.Is(err, ErrPasswordLength):
			return nil, huma.Error422UnprocessableEntity("Password harus 8 sampai 128 karakter.")
		case errors.Is(err, errNoSession):
			return nil, huma.Error401Unauthorized("Silakan login dulu.")
		default:
			logger.Error("change password failed", "error", err)
			return nil, huma.Error500InternalServerError("Terjadi kesalahan di server. Coba lagi.")
		}
	})
}
