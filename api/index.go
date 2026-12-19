// Package handler is Awoofle's only Vercel function. vercel.json sends every
// /api/... request here, and this passes it on to the router.
package handler

import (
	"net/http"

	"github.com/babianoo/awoofle/internal/router"
)

// Handler is the function Vercel calls for each request.
func Handler(w http.ResponseWriter, r *http.Request) {
	router.Mux().ServeHTTP(w, r)
}
