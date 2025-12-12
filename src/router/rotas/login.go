package rotas

import "trabalho_2.0/src/controllers"

var LoginR = Rota{
	URI:        "/login",
	Metodo:     "POST",
	Handler:     controllers.LoginController,
	RequerAuth: false,
}