package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Printf("notes-api listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, NewServer(NewStore())))
}
