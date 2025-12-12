package router

import (
	"github.com/gorilla/mux"
	"trabalho_2.0/src/router/rotas"
)

// Gerar creates and returns a new router instance
// Gerar cria e retorna uma nova instância de roteador
func Gerar() *mux.Router {
	r := mux.NewRouter()
	return rotas.Config(r)
}