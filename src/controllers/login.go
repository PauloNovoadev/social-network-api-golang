package controllers

import (
	"encoding/json"
	"io"
	"net/http"

	"trabalho_2.0/src/autenticacao"
	"trabalho_2.0/src/banco"
	"trabalho_2.0/src/modelos"
	"trabalho_2.0/src/repositorios"
	"trabalho_2.0/src/seguranca"
)

func LoginController(w http.ResponseWriter, r *http.Request) {
	corpoRequisicao, erro := io.ReadAll(r.Body)
	if erro != nil {
		http.Error(w, "Não foi possível ler o corpo da requisição", http.StatusUnprocessableEntity)
		return
	}

	var usuario modelos.Usuario 
	if erro = json.Unmarshal(corpoRequisicao, &usuario); erro != nil {
		http.Error(w, "Não foi possível converter o usuário para o formato esperado", http.StatusBadRequest)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		http.Error(w, "Não foi possível conectar ao banco de dados", http.StatusInternalServerError)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	usuarioSalvo, erro := repositorio.BuscarPorEmail(usuario.Email)
	if erro != nil {
		http.Error(w, "Usuário ou senha inválidos", http.StatusUnauthorized)
		return
	}
	if erro = seguranca.Verificacao(usuarioSalvo.Senha, usuario.Senha); erro != nil {
		http.Error(w, "Usuário ou senha inválidos", http.StatusUnauthorized)
		return
	}
	token, erro := autenticacao.GerarToken(usuarioSalvo.ID)
	if erro != nil {
		http.Error(w, "Não foi possível gerar o token de autenticação", http.StatusInternalServerError)
		return
	}
	w.Write([]byte(token))

}