package handler

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"homework/internal/model"
	"homework/internal/repository"
	"homework/internal/service"
	"net/http"
)

type Handler struct {
	service *service.WalletService
	repo    *repository.WalletRepo
}

func NewHandler(s *service.WalletService, r *repository.WalletRepo) *Handler {
	return &Handler{s, r}
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Post("/api/v1/wallet", h.Operate)
	r.Get("/api/v1/wallets/{id}", h.GetBalance)
	return r
}

func (h *Handler) Operate(w http.ResponseWriter, r *http.Request) {
	var req model.OperationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	if err := h.service.Process(r.Context(), req); err != nil {
		http.Error(w, err.Error(), 409)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	uid := uuid.MustParse(id)

	b, err := h.repo.GetBalance(r.Context(), uid)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}

	json.NewEncoder(w).Encode(map[string]int64{"balance": b})
}
