package main

import (
	server "cade/server"
	"fmt"
	"github.com/gorilla/mux"
	"net/http"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/api", server.ServerHandler).Methods("GET")

	fmt.Println("Listening on http://localhost:8009")
	http.ListenAndServe(":8009", r)
}
