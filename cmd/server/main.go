package main

import (
	"log"
	"net/http"

	"github.com/yugen870/parking-subscription-backend/internal/httpapi"
)

func main() {
	server := &http.Server{
		Addr:    ":8080",
		Handler: httpapi.NewRouter(),
	}

	log.Println("parking subscription backend listening on :8080")
	log.Fatal(server.ListenAndServe())
}
