package modelos

import (
	"errors"
	"strings"
	"time"

	"github.com/badoux/checkmail"
	"trabalho_2.0/src/seguranca"
)

type Usuario struct {
	ID       uint64    `json:"id,omitempty"`
	Nome     string    `json:"nome,omitempty"`
	Nick     string    `json:"nick,omitempty"`
	Email    string    `json:"email,omitempty"`
	Senha    string    `json:"senha,omitempty"`
	// Data_criacao represents the creation date and time of the user.
	// It is omitted from JSON marshaling if empty and maps to the data_criacao column in the database.
	Data_criacao time.Time `json:"data_criacao,omitzero" db:"data_criacao"`
}

func (usuario *Usuario) Preparar(etapa string)error {
	if erro := usuario.validar(etapa); erro != nil {
		return erro
	}

	usuario.formatar(etapa)
	return nil
}

func (usuario *Usuario) validar(etapa string) error {
	if usuario.Nome == "" {
		return errors.New("o nome é obrigatório e não pode estar em branco")
	}
	if usuario.Nick == "" {
		return errors.New("o nick é obrigatório e não pode estar em branco")
	}
	if usuario.Email == "" {
		return errors.New("o email é obrigatório e não pode estar em branco")
	}

	if erro := checkmail.ValidateFormat(usuario.Email); erro != nil {
		return errors.New("o email inserido é inválido")}
	if etapa == "cadastro" &&usuario.Senha == "" {
		return errors.New("a senha é obrigatória e não pode estar em branco")
	}

	return nil
}

func (usuario *Usuario) formatar(etapa string) {
	usuario.Nome = strings.TrimSpace(usuario.Nome)
	usuario.Nick = strings.TrimSpace(usuario.Nick)
	usuario.Email = strings.TrimSpace(usuario.Email)

	if etapa == "cadastro" {
		senhaHash, erro := seguranca.HashSenha(usuario.Senha)
		if erro != nil {
			return 
}
		usuario.Senha = string(senhaHash)
	}
}