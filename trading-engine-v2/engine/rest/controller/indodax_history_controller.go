package controller

import "net/http"

type IndodaxController interface {
	combinedHistory(w http.ResponseWriter, r *http.Request)
}
