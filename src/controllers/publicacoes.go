package controllers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"trabalho_2.0/src/autenticacao"
	"trabalho_2.0/src/banco"
	"trabalho_2.0/src/modelos"
	"trabalho_2.0/src/repositorios"
	"trabalho_2.0/src/respostas"
)

func CriarPublicacoes(w http.ResponseWriter, r *http.Request) {
	usuarioID, erro := autenticacao.ExtrairUsuarioID(r)
	if erro != nil {
		http.Error(w, "Não foi possível extrair o ID do usuário", http.StatusUnauthorized)
		return
	}

	corpoRequisicao, erro := io.ReadAll(r.Body)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnprocessableEntity, erro)
		return
	}

	var publicacao modelos.Publicacao
	if erro = json.Unmarshal(corpoRequisicao, &publicacao); erro != nil {
		respostas.Errojson(w,  http.StatusBadRequest, erro)
		return
	}

	publicacao.AutorID = usuarioID

	if erro = publicacao.Preparar(); erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.NovoRepositorioDePublicacoes(db)
	publicacaoID, erro := repositorio.Criar(publicacao)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	publicacao.ID = publicacaoID
	respostas.JsonReq(w, http.StatusCreated, publicacao)
}

func BuscarPublicacoes(w http.ResponseWriter, r *http.Request) {
	usuarioID, erro := autenticacao.ExtrairUsuarioID(r)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, erro)
		return
	}
	db, erro := banco.Conectar()
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	defer db.Close()

	repositorio := repositorios.NovoRepositorioDePublicacoes(db)
	publicacoes, erro := repositorio.Buscar(usuarioID)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	respostas.JsonReq(w, http.StatusOK, publicacoes)
}

func BuscarPublicao(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)
	publicacaoID, erro := strconv.ParseUint(objetos["publicacaoId"], 10, 64)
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

	repositorio := repositorios.NovoRepositorioDePublicacoes(db)
	publicacao, erro := repositorio.BuscarPorID(publicacaoID)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	respostas.JsonReq(w, http.StatusOK, publicacao)

}

func AtualizarPublicacao(w http.ResponseWriter, r *http.Request) {
	usuarioID, erro := autenticacao.ExtrairUsuarioID(r)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, erro)
		return
	}
	objetos := mux.Vars(r)
	publicacaoID, erro := strconv.ParseUint(objetos["publicacaoId"], 10, 64)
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

	repositorio := repositorios.NovoRepositorioDePublicacoes(db)
	publicacaoSalvanoBanco, erro := repositorio.BuscarPorID(publicacaoID)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	if publicacaoSalvanoBanco.AutorID != usuarioID {
		respostas.Errojson(w, http.StatusForbidden, erro)
		return
	}

	corpoRequisicao, erro := io.ReadAll(r.Body)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnprocessableEntity, erro)
		return
	}
	var publicacao modelos.Publicacao
	if erro = json.Unmarshal(corpoRequisicao, &publicacao); erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}

	if erro = publicacao.Preparar(); erro != nil {
		respostas.Errojson(w, http.StatusBadRequest, erro)
		return
	}

	if erro := repositorio.Atualizar(publicacaoID, publicacao); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JsonReq(w, http.StatusNoContent, nil)
}

func DeletarPublicacao(w http.ResponseWriter, r *http.Request) {
	usuarioID, erro := autenticacao.ExtrairUsuarioID(r)
	if erro != nil {
		respostas.Errojson(w, http.StatusUnauthorized, erro)
		return
	}
	objetos := mux.Vars(r)
	publicacaoID, erro := strconv.ParseUint(objetos["publicacaoId"], 10, 64)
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

	repositorio := repositorios.NovoRepositorioDePublicacoes(db)
	publicacaoSalvanoBanco, erro := repositorio.BuscarPorID(publicacaoID)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
	if publicacaoSalvanoBanco.AutorID != usuarioID {
		respostas.Errojson(w, http.StatusForbidden, errors.New("nao é possível deletar a publicacao de outro usuario"))
		return
	}

	if erro := repositorio.Deletar(publicacaoID); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}

	respostas.JsonReq(w, http.StatusNoContent, nil)

	
}

func BuscarPublicacoesPorUsuario(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)
	usuarioID, erro := strconv.ParseUint(objetos["usuarioId"], 10, 64)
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

	repositorio := repositorios.NovoRepositorioDePublicacoes(db)
	publicacoes, erro := repositorio.BuscarPorUsuario(usuarioID)
	if erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	} 
	respostas.JsonReq(w, http.StatusOK, publicacoes)
}

func CurtirPublicacao(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)
	publicacaoID, erro := strconv.ParseUint(objetos["publicacaoId"], 10, 64)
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
	repositorio := repositorios.NovoRepositorioDePublicacoes(db)
	if erro := repositorio.Curtir(publicacaoID); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
}

func DescurtirPublicacao(w http.ResponseWriter, r *http.Request) {
	objetos := mux.Vars(r)
	publicacaoID, erro := strconv.ParseUint(objetos["publicacaoId"], 10, 64)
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
	repositorio := repositorios.NovoRepositorioDePublicacoes(db)
	if erro := repositorio.Descurtir(publicacaoID); erro != nil {
		respostas.Errojson(w, http.StatusInternalServerError, erro)
		return
	}
}