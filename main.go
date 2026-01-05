package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	log.SetFlags(0)
    log.SetPrefix("[INFO] ")

	port := flag.Int("port", 0, "Port to run proxy on")
	origin := flag.String("origin", "", "Origin server URL")
	clearCache := flag.Bool("clear-cache", false, "Clear cache")

	flag.Parse()

	// clear cache (will handle later)
	if *clearCache {
		fmt.Println("Cache cleared(not yet implemented)")
		return
	}

	if *port == 0 || *origin == "" {
		log.Fatal("Usage: caching-proxy --port <number> --origin <url>")
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Caching proxy alive\n"))
	})

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Proxy running on http://localhost%s\n", addr)
	log.Printf("Forwarding to origin: %s\n", *origin)

	err := http.ListenAndServe(addr, mux)
	log.Fatal("Server stopped:", err)
}