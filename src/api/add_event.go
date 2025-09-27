package api

import (
	"net/http"
)

func AddEvent(w http.ResponseWriter, r *http.Request) {
	r.Header.Get("X-Auth-Token")
}
