package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/bed787/golang-homework/docs"
	"github.com/bed787/golang-homework/internal/domain"
	"github.com/bed787/golang-homework/internal/usecase"
	swaggerFiles "github.com/swaggo/files/v2"
)

type HTTPHandler struct {
	uc usecase.MovieUseCase
}

type movieResponse struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Year     int32  `json:"year"`
	Director string `json:"director"`
}

type failureResponse struct {
	ID      int64  `json:"id"`
	Message string `json:"message"`
}

func NewHTTPHandler(uc usecase.MovieUseCase) http.Handler {
	h := &HTTPHandler{uc: uc}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /load-movies", h.loadMovies)
	mux.HandleFunc("GET /last-movie", h.lastMovie)
	mux.HandleFunc("GET /swagger/index.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(docs.SwaggerHTML)
	})
	mux.HandleFunc("GET /swagger/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(docs.OpenAPI)
	})
	mux.Handle("GET /swagger/", http.StripPrefix("/swagger/", http.FileServer(http.FS(swaggerFiles.FS))))
	return mux
}

func (h *HTTPHandler) loadMovies(w http.ResponseWriter, r *http.Request) {
	from, errFrom := strconv.ParseInt(r.URL.Query().Get("from"), 10, 64)
	to, errTo := strconv.ParseInt(r.URL.Query().Get("to"), 10, 64)
	if errFrom != nil || errTo != nil {
		writeError(w, domain.ErrInvalidRange)
		return
	}
	result, err := h.uc.LoadMovies(r.Context(), from, to)
	if err != nil {
		writeError(w, err)
		return
	}
	statusCode := http.StatusOK
	if len(result.Failures) > 0 {
		failures := make([]failureResponse, 0, len(result.Failures))
		for _, f := range result.Failures {
			failures = append(failures, failureResponse{ID: f.ID, Message: f.Message})
		}
		raw, _ := json.Marshal(failures)
		w.Header().Set("X-Movie-Errors", string(raw))
		statusCode = http.StatusMultiStatus
	}
	movies := make([]movieResponse, 0, len(result.Movies))
	for _, m := range result.Movies {
		movies = append(movies, movieResponse{ID: m.ID, Title: m.Title, Year: m.Year, Director: m.Director})
	}
	writeJSON(w, statusCode, movies)
}

func (h *HTTPHandler) lastMovie(w http.ResponseWriter, r *http.Request) {
	m, err := h.uc.GetLastMovie(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, movieResponse{ID: m.ID, Title: m.Title, Year: m.Year, Director: m.Director})
}

func writeError(w http.ResponseWriter, err error) {
	statusCode := http.StatusBadGateway
	switch {
	case errors.Is(err, domain.ErrInvalidRange):
		statusCode = http.StatusBadRequest
	case errors.Is(err, domain.ErrNotFound):
		statusCode = http.StatusNotFound
	case errors.Is(err, context.DeadlineExceeded):
		statusCode = http.StatusGatewayTimeout
	case errors.Is(err, context.Canceled):
		statusCode = http.StatusRequestTimeout
	}
	writeJSON(w, statusCode, map[string]string{"error": err.Error()})
}

func writeJSON(w http.ResponseWriter, statusCode int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(value)
}
