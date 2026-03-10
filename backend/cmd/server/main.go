package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {

	router := chi.NewRouter()

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("marketplace api running"))
	})

	fmt.Println("server running on :8080")

	http.ListenAndServe(":8080", router)
}
