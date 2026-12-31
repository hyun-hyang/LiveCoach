package main

import (
	"livecoach/internal/mobile"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	root := filepath.Join(home, "LiveCoach-Mobile")
	server := http.Server{Addr: "127.0.0.1:8173", Handler: mobile.Handler(root, os.Getenv("LIVECOACH_UPLOAD"), os.Getenv("LIVECOACH_VIEW")), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second}
	log.Println(server.Addr, root)
	log.Fatal(server.ListenAndServe())
}
