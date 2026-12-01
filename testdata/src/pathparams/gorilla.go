package pathparams

import (
	"net/http"

	"github.com/gorilla/mux"
)

// gorilla/mux: mux.Vars(r) maps variable names to values.
func gorillaVars(w http.ResponseWriter, r *http.Request) {
	requests.WithLabelValues(mux.Vars(r)["id"]).Inc() // want `value comes from path parameter \(mux\.Vars\(r\)\)$`
}

func gorillaVarsRange(w http.ResponseWriter, r *http.Request) {
	for _, v := range mux.Vars(r) {
		requests.WithLabelValues(v).Inc() // want `value comes from path parameter \(mux\.Vars\(r\)\)$`
	}
}

func gorillaVarNames(w http.ResponseWriter, r *http.Request) {
	for name := range mux.Vars(r) {
		requests.WithLabelValues(name).Inc()
	}
}
