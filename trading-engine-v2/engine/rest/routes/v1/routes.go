package v1

import (
	"github.com/gorilla/mux"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/middleware"
)

func Initialize(r *mux.Router) {
	//sr := r.PathPrefix("/v1").Subrouter()
	//
	//Auth(sr)

	authorizedR := r.PathPrefix("/v1").Subrouter()
	authorizedR.Use(middleware.RestApplicationAuthMiddleware)

	// call all routes
	TrendIndicatorRoutes(authorizedR)
}
