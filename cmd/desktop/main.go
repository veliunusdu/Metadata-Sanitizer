package main

import (
	"fmt"
	"log"
	"net/http"
	"metadata-sanitizer/internal/server"
	"github.com/webview/webview_go"
)

func main() {
	srv := server.NewServer()
	mux := srv.Routes()

	port := 8080
	go func() {
		log.Printf("Internal server starting on http://localhost:%d", port)
		if err := http.ListenAndServe(fmt.Sprintf(":%d", port), mux); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	debug := true
	w := webview.New(debug)
	defer w.Destroy()
	w.SetTitle("Metadata Sanitizer Desktop")
	w.SetSize(800, 600, webview.HintNone)
	w.Navigate(fmt.Sprintf("http://localhost:%d", port))
	w.Run()
}
