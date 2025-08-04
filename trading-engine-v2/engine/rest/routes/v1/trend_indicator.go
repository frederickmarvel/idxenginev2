package v1

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/injector/inject"
)

func TrendIndicatorRoutes(r *mux.Router) {
	ctrl, err := inject.InitializeTrendIndicatorController()
	if err != nil {
		fmt.Printf("Failed to initialize trend indicator controller: %v\n", err)
		return
	}

	sr := r.PathPrefix("/trend").Subrouter()

	sr.HandleFunc("/update", ctrl.Update).Methods(http.MethodGet)
	sr.HandleFunc("/check", ctrl.Check).Methods(http.MethodGet)
}
