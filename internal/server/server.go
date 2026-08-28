package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	log        *log.Logger
	httpServer *http.Server
}

func New(logger *log.Logger) *Server {
	mux := http.NewServeMux()

	h := handlers.New(logger)
	mux.HandleFunc("/", h.Index)
	mux.HandleFunc("/upload", h.Upload)

	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{log: logger, httpServer: httpServer}

}

func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}
