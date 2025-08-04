package controller

import "net/http"

type TrendIndicatorController interface {
	Update(w http.ResponseWriter, r *http.Request)
	Check(w http.ResponseWriter, r *http.Request)
}
