package server

import (
	"cade/models"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
)

var signalStore struct {
	sync.Mutex
	nextID uint64
	items  []models.Signal
}

func GetSignal(w http.ResponseWriter, r *http.Request) {
	signalStore.Lock()
	items := append([]models.Signal{}, signalStore.items...)
	signalStore.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func PostSignal(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var item *models.Signal
	if err := decoder.Decode(&item); err != nil || item == nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		http.Error(w, "Expected a valid signal JSON object", http.StatusBadRequest)
		return
	}

	signalStore.Lock()
	signalStore.nextID++
	item.ID = signalStore.nextID
	signalStore.items = append(signalStore.items, *item)
	signalStore.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

func DeleteSignal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Invalid signal ID", http.StatusBadRequest)
		return
	}

	signalStore.Lock()
	for i, item := range signalStore.items {
		if item.ID == id {
			signalStore.items = slices.Delete(signalStore.items, i, i+1)
			signalStore.Unlock()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	signalStore.Unlock()
	http.NotFound(w, r)
}
