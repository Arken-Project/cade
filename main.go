package main

import (
	server "cade/server"
	"flag"
	"github.com/gorilla/mux"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
)

func main() {
	port := flag.Int("port", 8009, "HTTP port")
	domain := flag.String("domain", "localhost", "Public hostname")
	data := flag.String("data", ".", "Data directory")
	flag.Parse()

	if *port < 1 || *port > 65535 {
		log.Fatal("cade: Port must be between 1 and 65535")
	}
	if err := os.MkdirAll(*data, 0755); err != nil {
		log.Fatalf("cade: Cannot prepare data directory %q: %v", *data, err)
	}
	if err := ensureKeys(*data); err != nil {
		log.Fatalf("cade: Cannot prepare Ed25519 keys: %v", err)
	}

	r := mux.NewRouter()

	r.HandleFunc("/api", server.ServerHandler).Methods("GET")
	r.HandleFunc("/api/signal", server.GetSignal).Methods("GET")
	r.HandleFunc("/api/signal", server.PostSignal).Methods("POST")
	r.HandleFunc("/api/signal/{id}", server.DeleteSignal).Methods("DELETE")

	portNumber := strconv.Itoa(*port)
	listener, err := net.Listen("tcp", ":"+portNumber)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("cade: Listening on http://%s (data: %s)", net.JoinHostPort(*domain, portNumber), *data)
	log.Fatal(http.Serve(listener, r))
}
