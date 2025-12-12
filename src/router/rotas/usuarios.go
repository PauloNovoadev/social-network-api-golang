package rotas

import (
	"net/http"

	"trabalho_2.0/src/controllers"
)

var rotasUsuarios = []Rota{
	{
		URI:        "/usuarios",
		Metodo:     http.MethodPost,
		Handler:    controllers.CriarUsuario,
		RequerAuth: false,
	},
	{
		URI:        "/usuarios",
		Metodo:     http.MethodGet,
		Handler:    controllers.ObtendotodosUsuarios,
		RequerAuth: true,
	},
	{
		URI:        "/usuarios/{id}",
		Metodo:     http.MethodGet,
		Handler:    controllers.ObterUsuario,
		RequerAuth: true,
	},
	{
		URI:        "/usuarios/{id}",
		Metodo:     http.MethodPut,
		Handler:    controllers.AtualizarUsuario,
		RequerAuth: true,
	},
	{
		URI:        "/usuarios/{id}",
		Metodo:     http.MethodDelete,
		Handler:    controllers.DeletarUsuario,
		RequerAuth: true,
	},


	{
		URI: "/usuarios/{id}/seguir",
		Metodo: http.MethodPost,
		Handler: controllers.SeguirUsuario,
		RequerAuth: true,
	},

	{
		URI: "/usuarios/{id}/parar-de-seguir",
		Metodo: http.MethodPost,
		Handler: controllers.PararDeSeguirUsuario,
		RequerAuth: true,
	},

	{
		URI: "/usuarios/{id}/seguidores",
		Metodo: http.MethodGet,
		Handler: controllers.ObterSeguidores,
		RequerAuth: true,
	},
	{
		URI: "/usuarios/{id}/seguindo",
		Metodo: http.MethodGet,
		Handler: controllers.BuscarSeguindo,
		RequerAuth: true,
	},
	{
		URI: "/usuarios/{id}/atualizar-senha",
		Metodo: http.MethodPost,
		Handler: controllers.AtualizarSenha,
		RequerAuth: true,
	},
}
