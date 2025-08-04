package v1

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/injector/inject"
)

func IndodaxRoutes(r *mux.Router) {
	ctrl, err := inject.InitializeIndodaxController()
	if err != nil {
		fmt.Printf("Failed to initialize indodax controller: %v\n", err)
		return
	}

	sr := r.PathPrefix("/indodax").Subrouter()

	sr.HandleFunc("/combined-history", ctrl.combinedHistory).Methods(http.MethodGet)
}
