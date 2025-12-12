package rotas

import (
	"net/http"

	"github.com/gorilla/mux"
	"trabalho_2.0/src/middlewares"
)

// Rota represents a single route in the application
// Rota representa uma única rota na aplicação
type Rota struct {
	URI        string
	Metodo     string
	Handler    func(http.ResponseWriter, *http.Request)
	RequerAuth bool
}
// Example handler function
// Função de exemplo para manipulação de rota
var ListarUsuarios = func(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Listando usuários"))
}
 // Config configures the routes for the application
 // Configura as rotas para a aplicação
func Config(r *mux.Router) *mux.Router{
	rotas := rotasUsuarios
	rotas = append(rotas, LoginR)
	rotas = append(rotas, rotasPublicaçoes...)

	for _, rota := range rotas {
        if rota.RequerAuth {
		r.HandleFunc(rota.URI,
		middlewares.Logger(middlewares.AutenteticarMiddleware(rota.Handler)),
		).Methods(rota.Metodo)
		} else { 
			r.HandleFunc(rota.URI,
				middlewares.Logger(rota.Handler),
			).Methods(rota.Metodo)
			
		}



		r.HandleFunc(rota.URI, rota.Handler).Methods(rota.Metodo)
	}
	return r

}