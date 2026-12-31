package main

import (
	"context"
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
	var app http.Handler
	if os.Getenv("LIVECOACH_AUTOMATIC") == "1" {
		app, err = mobile.Automatic(context.Background(), root, upload, password)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		app = mobile.Handler(root, upload, password)
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:8173")
	if err != nil {
		log.Fatal(err)
	}
	server := http.Server{Addr: ln.Addr().String(), Handler: app, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second}
	fmt.Println(server.Addr)
	log.Fatal(server.Serve(ln))
}
