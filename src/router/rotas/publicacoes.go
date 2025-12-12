package rotas

import (
	"net/http"

	"trabalho_2.0/src/controllers"
)

var rotasPublicaçoes = []Rota{
	{
		URI:    "/publicacoes",
		Metodo: http.MethodPost,
		Handler: controllers.CriarPublicacoes,
		RequerAuth: true,
	},

	{
		URI:    "/publicacoes",
		Metodo: http.MethodGet,
		Handler: controllers.BuscarPublicacoes,
		RequerAuth: true,
	},

	{
		URI:    "/publicacoes/{publicacaoId}",
		Metodo: http.MethodGet,
		Handler: controllers.BuscarPublicao,
		RequerAuth: true,
	},

	{
		URI:    "/publicacoes/{publicacaoId}",
		Metodo: http.MethodPut,
		Handler: controllers.AtualizarPublicacao,
		RequerAuth: true,
	},

	{
		URI:    "/publicacoes/{publicacaoId}",
		Metodo: http.MethodDelete,
		Handler: controllers.DeletarPublicacao,
		RequerAuth: true,
	},
	{
		URI: "/usuarios/{usuarioId}/publicacoes",
		Metodo: http.MethodGet,
		Handler: controllers.BuscarPublicacoesPorUsuario,
		RequerAuth: true,
	},
	{
		URI: "/publicacoes/{publicacaoId}/curtir",
		Metodo: http.MethodPost,
		Handler: controllers.CurtirPublicacao,
		RequerAuth: true,
	},
		{
		URI: "/publicacoes/{publicacaoId}/descurtir",
		Metodo: http.MethodPost,
		Handler: controllers.DescurtirPublicacao,
		RequerAuth: true,
	},
}