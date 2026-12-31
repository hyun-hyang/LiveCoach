package main

import (
	"fmt"
	"livecoach/internal/mobile"
	"log"
	"net"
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
	if path := os.Getenv("LIVECOACH_ROOT"); path != "" {
		root = path
	}
	upload, password := os.Getenv("LIVECOACH_UPLOAD"), os.Getenv("LIVECOACH_VIEW")
	if ticket := os.Getenv("LIVECOACH_LOCAL_TICKET"); ticket != "" {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			log.Fatal(err)
		}
		addr := ln.Addr().String()
		local := http.Server{Handler: mobile.LocalHandler(root, addr, ticket, upload, password), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second}
		fmt.Println(addr)
		log.Fatal(local.Serve(ln))
	}
	server := http.Server{Addr: "127.0.0.1:8173", Handler: mobile.Handler(root, os.Getenv("LIVECOACH_UPLOAD"), os.Getenv("LIVECOACH_VIEW")), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second}
	log.Println(server.Addr, root)
	log.Fatal(server.ListenAndServe())
}
