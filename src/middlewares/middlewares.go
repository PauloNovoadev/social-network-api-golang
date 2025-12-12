package middlewares

import (
	"log"
	"net/http"

	"trabalho_2.0/src/autenticacao"
)

func Logger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.RequestURI, r.Host)
		next(w, r)
	}}

func AutenteticarMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request){
	token, err := autenticacao.ValidarToken(r)
	if err != nil || !token.Valid {
		http.Error(w, "Acesso não autorizado", http.StatusUnauthorized)
		return
	}
	next(w, r)
}}