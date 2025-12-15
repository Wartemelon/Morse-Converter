package main

import (
	"log"
	"net/http"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	var l *log.Logger
	s := server.Create(l)
	if err := http.ListenAndServe(s.Server.Addr, s.Server.Handler); err != nil {
		log.Fatal(err)
	}
}
