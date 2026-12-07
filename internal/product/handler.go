package product

import (
	"net/http"

	"chat/internal/store"
)

type Handler struct {
	q *store.Queries
}

func NewHandler(q *store.Queries) *Handler {
	return &Handler{
		q: q,
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
}
