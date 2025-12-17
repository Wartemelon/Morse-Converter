package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type MyServer struct {
	Logger *log.Logger
	Server *http.Server
}

func Create(l *log.Logger) *MyServer {
	router := http.NewServeMux()
	router.HandleFunc("/", handlers.RootHandler)
	router.HandleFunc("/upload", handlers.UploadHandler)

	server := &http.Server{
		Addr: ":8080",
		Handler: router,
		ErrorLog: l,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 15 * time.Second,
	}

	return &MyServer{
		Logger: l,
		Server: server,
	}
}
