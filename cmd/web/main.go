package main

import (
	"fmt"
	"log"
	"net/http"
	"metadata-sanitizer/internal/server"
)

func main() {
	srv := server.NewServer()
	mux := srv.Routes()

	port := ":8080"
	fmt.Printf("Web server starting on http://localhost%s\n", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
