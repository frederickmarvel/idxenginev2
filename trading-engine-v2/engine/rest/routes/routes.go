package routes

import (
	"github.com/gorilla/mux"
	v1 "gitlab.com/dana-kripto-indonesia/trading-engine-v2/engine/rest/routes/v1"
)

func Initialize(r *mux.Router) {
	// Root
	//r.Get("").Handler(http.FileServer(http.Dir("/page")))
	//r.Get("/").Handler(http.FileServer(http.Dir("/page")))

	v1.Initialize(r)
}
