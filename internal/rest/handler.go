package rest

import (
	"encoding/json"
	"main/ozon_fintech/internal/domain"
	"main/ozon_fintech/internal/service"
	"net/http"
	"strings"
)

type Handler struct {
	createShortURL *service.CreateShortLinkservice
	resolveOrig    *service.ResolveShortUrlservice
}

func NewHandler(create *service.CreateShortLinkservice, resolve *service.ResolveShortUrlservice) *Handler {
	return &Handler{
		createShortURL: create,
		resolveOrig:    resolve,
	}

}

// POSTCreateShortLink godoc
// @Summary Принимает длинную, возвращает в бади короткую ссылку
// @Accept json
// @Produce json
// @Param request body CreateRequest true "original url"
// @Success 200 {object} CreateResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /shorten [post]
func (h *Handler) POSTCreateShortLink(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}
	short, err := h.createShortURL.AssignNewLink(req.URL)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	resp := CreateResponse{
		Short: short,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// GETOrigByShort godoc
// @Summary Возвращает в бади оригинальную ссылку по короткой
// @Accept json
// @Produce json
// @Param short path string true "short url"
// @Success 200
// @Failure 404
// @Router /{short} [get]
func (h *Handler) GETOrigByShort(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	short := strings.TrimPrefix(r.URL.Path, "/")
	if short == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "short url is empty"})
		return
	}
	orig, err := h.resolveOrig.ResolveShortToOrig(short)
	if err != nil {
		if err == domain.ErrNotFound {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "short url not found"})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"original": orig})
}
