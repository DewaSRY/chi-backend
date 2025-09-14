package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

var port = ":8080"

func main() {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("root."))
	})

	log.Printf("server_running_on %s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("error_running_server: %v", err)
	}

}
