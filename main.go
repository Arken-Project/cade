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
	r.HandleFunc("/api/signal", server.GetSignal).Methods("GET")
	r.HandleFunc("/api/signal", server.PostSignal).Methods("POST")
	r.HandleFunc("/api/signal/{id}", server.DeleteSignal).Methods("DELETE")

	fmt.Println("Listening on http://localhost:8009")
	http.ListenAndServe(":8009", r)
}
