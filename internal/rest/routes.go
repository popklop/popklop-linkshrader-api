package rest

import (
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, handler *Handler) {
	mux.HandleFunc("/shorten", handler.POSTCreateShortLink)
	mux.HandleFunc("/", handler.GETOrigByShort)
}
