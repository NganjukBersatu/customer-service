package ticket

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/NganjukBersatu/customer-service/backend/internal/ticket/ticketdb"
)

type Item struct {
	ID           string    `json:"id"`
	TicketNumber string    `json:"ticket_number"`
	Title        string    `json:"title"`
	ProductName  string    `json:"product_name"`
	Priority     string    `json:"priority"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type Reply struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

type listInput struct {
	Status  string `query:"status"`
	Product string `query:"product"`
	Search  string `query:"search" maxLength:"150"`
	After   string `query:"after" format:"uuid"`
	Limit   int32  `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type listOutput struct {
	Body struct {
		Items      []Item `json:"items"`
		NextCursor string `json:"next_cursor"`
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

type detailOutput struct {
	Body struct {
		Item
		Category    string  `json:"category"`
		Impact      string  `json:"impact"`
		Description string  `json:"description"`
		Replies     []Reply `json:"replies"`
	}
}

type followUpInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Status   string `json:"status" enum:"waiting,in_progress,resolved,rejected"`
		Priority string `json:"priority" enum:"urgent,medium,low"`
		Reply    string `json:"reply" maxLength:"5000"`
	}
}

// Register mendaftarkan rute aduan; login belum dipasang.
func Register(api huma.API, s *Service, logger *slog.Logger) {
	fail := func(err error) error {
		switch {
		case errors.Is(err, errNotFound):
			return huma.Error404NotFound("ticket not found")
		case errors.Is(err, errReplyRequired):
			return huma.NewError(http.StatusBadRequest, "reply required")
		}
		logger.Error("ticket request failed", "error", err)
		return huma.Error500InternalServerError("internal error")
	}

	huma.Get(api, "/v1/tickets", func(ctx context.Context, in *listInput) (*listOutput, error) {
		rows, next, err := s.list(ctx, ticketdb.ListTicketsParams{
			Status: in.Status, Product: in.Product, Search: in.Search,
			After: in.After, PageLimit: in.Limit,
		})
		if err != nil {
			return nil, fail(err)
		}
		out := &listOutput{}
		out.Body.NextCursor = next
		out.Body.Items = make([]Item, 0, len(rows))
		for _, r := range rows {
			out.Body.Items = append(out.Body.Items, Item(r))
		}
		return out, nil
	})

	huma.Get(api, "/v1/products", func(ctx context.Context, _ *struct{}) (*productsOutput, error) {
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
		out := &detailOutput{}
		out.Body.Item = Item{row.ID, row.TicketNumber, row.Title, row.ProductName, row.Priority, row.Status, row.CreatedAt}
		out.Body.Category, out.Body.Impact, out.Body.Description = row.Category, row.Impact, row.Description
		out.Body.Replies = make([]Reply, 0, len(replies))
		for _, r := range replies {
			out.Body.Replies = append(out.Body.Replies, Reply(r))
		}
		return out, nil
	})

	huma.Patch(api, "/v1/tickets/{id}", func(ctx context.Context, in *followUpInput) (*struct{}, error) {
		err := s.followUp(ctx, ticketdb.UpdateTicketParams{
			ID: in.ID, Status: in.Body.Status, Priority: in.Body.Priority, Reply: in.Body.Reply,
		})
		if err != nil {
			return nil, fail(err)
		}
		return nil, nil
	})
}
