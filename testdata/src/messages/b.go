package messages

import "net/http"

// Sources in two files: those of a.go come first.
func third(w http.ResponseWriter, r *http.Request) { observe(r.Referer()) }
