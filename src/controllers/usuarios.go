package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"trabalho_2.0/src/autenticacao"
	"trabalho_2.0/src/banco"
	"trabalho_2.0/src/modelos"
	"trabalho_2.0/src/repositorios"
	"trabalho_2.0/src/respostas"
	"trabalho_2.0/src/seguranca"
)

func CriarUsuario(w http.ResponseWriter, r *http.Request) {
	bodyRequest, erro := io.ReadAll(r.Body)
	if erro != nil {
		http.Error(w, "Não foi possível ler o corpo da requisição", http.StatusBadRequest)
		respostas.Errojson(w, http.StatusUnprocessableEntity, erro)
		return
	}

	var usuario modelos.Usuario
	if erro := json.Unmarshal(bodyRequest, &usuario); erro != nil {
		http.Error(w, "Não foi possível converter o usuário para struct", http.StatusBadRequest)
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	if erro = usuario.Preparar("cadastro"); erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		http.Error(w, "Não foi possível conectar ao banco de dados", http.StatusInternalServerError)
		respostas.Errojson(w, http.StatusInternalServerError, erro)
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	usuario.ID, erro = repositorio.Criar(usuario)
	fmt.Fprintf(w, "Usuário criado com sucesso: %d", usuario.ID)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
	}

	respostas.JsonReq(w, http.StatusCreated, usuario)
    
}

func ObtendotodosUsuarios(w http.ResponseWriter, r *http.Request) {
	nomeOuNick := strings.ToLower(r.URL.Query().Get("usuario"))

	db, erro := banco.Conectar()

	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	usuarios, erro := repositorio.BuscarPorNomeOuNick(nomeOuNick)

	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
		
	respostas.JsonReq(w, http.StatusOK, usuarios)
}
func ObterUsuario(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)

	usuarioID, erro := strconv.ParseUint(objetos["id"], 10, 64)
	if erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	 repositorio := repositorios.InicializarRepositorioUsuarios(db)
    usuario, erro := repositorio.BuscarPorID(usuarioID)
    
	if erro != nil{
	respostas.JsonReq(w, http.StatusOK,usuarioID)
return
}
 if usuario.ID == 0 {
        respostas.Errojson(w, http.StatusNotFound, errors.New("usuário não encontrado"))
        return
    }

	respostas.JsonReq(w, http.StatusOK, usuario)

}


func AtualizarUsuario(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)

	usuarioID, erro := strconv.ParseUint(objetos["id"], 10, 64)
	if erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
    usuarioIDToken, erro := autenticacao.ExtrairUsuarioID(r)
		if erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, erro)
		return
	}

	if usuarioID != usuarioIDToken {
		respostas.Errojson(w, http.StatusForbidden, errors.New("não é possível atualizar um usuário que não seja o seu"))
		return
	}

	corpoRequisicao, erro := io.ReadAll(r.Body)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnprocessableEntity, erro)
		return
	}

	var usuario modelos.Usuario
	if erro = json.Unmarshal(corpoRequisicao, &usuario); erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}

	if erro = usuario.Preparar("atualizacao"); erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	
	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	if erro = repositorio.Atualizar(usuarioID, usuario); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	respostas.JsonReq(w, http.StatusNoContent, nil)

	
}	

func DeletarUsuario(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)
	usuarioID, erro := strconv.ParseUint(objetos["id"], 10, 64)
	if erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
    usuarioIDToken, erro := autenticacao.ExtrairUsuarioID(r)
		if erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, erro)
		return
	}
	if usuarioID != usuarioIDToken {
		respostas.Errojson(w, http.StatusForbidden, errors.New("não é possível deletar um usuário que não seja o seu"))
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	if erro = repositorio.Deletar(usuarioID); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}

}
func SeguirUsuario(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)
	seguidorID, erro := autenticacao.ExtrairUsuarioID(r)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, erro)
		return
	}
	seguidoID, erro := strconv.ParseUint(objetos["id"], 10, 64)
	if erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	if seguidoID == seguidorID {
		respostas.Errojson(w, http.StatusForbidden, errors.New("não é possível seguir você mesmo"))
		return
	}
	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	if erro = repositorio.Seguir(seguidorID, seguidoID); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JsonReq(w, http.StatusNoContent, nil)

}

func PararDeSeguirUsuario(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)
	seguidorID, erro := autenticacao.ExtrairUsuarioID(r)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, erro)
		return
	}
	seguidoID, erro := strconv.ParseUint(objetos["id"], 10, 64)
	if erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	if seguidorID == seguidoID {
		respostas.Errojson(w, http.StatusForbidden, errors.New("não é possível parar de seguir você mesmo"))
		return
	}
	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	if erro = repositorio.PararDeSeguir(seguidorID, seguidoID); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	respostas.JsonReq(w, http.StatusNoContent, nil)

}

func ObterSeguidores(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)

	usuarioID, erro := strconv.ParseUint(objetos["id"], 10, 64)
	if erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	seguidores, erro := repositorio.BuscarSeguidores(usuarioID)

	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	respostas.JsonReq(w, http.StatusOK, seguidores)}

func BuscarSeguindo(w http.ResponseWriter, r *http.Request){
	objetos := mux.Vars(r)
	usuarioID, erro := strconv.ParseUint(objetos["id"], 10, 64)
	if erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	seguindo, erro := repositorio.BuscarSeguindo(usuarioID)

	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	respostas.JsonReq(w, http.StatusOK, seguindo)
}

func AtualizarSenha(w http.ResponseWriter, r *http.Request){
	objetos := mux.Vars(r)
	usuarioID, erro := strconv.ParseUint(objetos["id"], 10, 64)
	if erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	usuarioIDToken, erro := autenticacao.ExtrairUsuarioID(r)
		if erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, erro)
		return
	}
	if usuarioID != usuarioIDToken {
		respostas.Errojson(w, http.StatusForbidden, errors.New("não é possível atualizar a senha de um usuário que não seja o seu"))
		return
	}
	corpoRequisicao, erro := io.ReadAll(r.Body)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnprocessableEntity, erro)
		return
	}

	var senha modelos.Senha
	if erro = json.Unmarshal(corpoRequisicao, &senha); erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}
	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.InicializarRepositorioUsuarios(db)
	senhaAtualNoBanco, erro := repositorio.BuscarSenha(usuarioID)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	if erro = seguranca.Verificacao(senhaAtualNoBanco, senha.Atual); erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, errors.New("a senha atual informada não confere"))
		return
	}
    
	senhaHash, erro := seguranca.HashSenha(senha.Nova)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	if erro = repositorio.AtualizarSenha(usuarioID, string(senhaHash)); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JsonReq(w, http.StatusNoContent, nil)

}