package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

var DefaultPort = 8080
var DefaultAddress = ""

type Server struct {
	*http.ServeMux

	Address string
	Port    int
}

func New() *Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		slog.Info("new request")
		response := map[string]string{"status": "OK", "version": "bananas"}

		body, err := json.Marshal(response)
		if err != nil {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte("{}"))

			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write(body)
	})

	return &Server{mux, DefaultAddress, DefaultPort}
}

func (s *Server) addr() string {
	if s.Address == "" {
		s.Address = DefaultAddress
	}

	if s.Port == 0 {
		s.Port = DefaultPort
	}

	return fmt.Sprintf("%s:%d", s.Address, s.Port)
}

func (s *Server) Listen(ctx context.Context) error {
	addr := s.addr()

	slog.InfoContext(ctx, fmt.Sprintf("server listening to %s", addr))

	return http.ListenAndServe(addr, s)
}
