package modelos

import (
	"errors"
	"strings"
	"time"
)

type Publicacao struct {
	ID        uint64 `json:"id,omitempty"`
	Titulo    string `json:"titulo,omitempty"`
	Conteudo  string `json:"conteudo,omitempty"`
	AutorID   uint64 `json:"autorId,omitempty"`
	AutorNick string `json:"autorNick,omitempty"`
	Curtidas  uint64 `json:"curtidas,omitempty"`
	CriadaEm  time.Time `json:"criadaEm,omitempty"`
}
 // Preparar chama os métodos para validar e formatar a publicação.
 // Preparar calls the methods to validate and format the publication.
func (publicacao *Publicacao) Preparar()error {
	if erro := publicacao.validar(); erro != nil {
		return erro
	}

	publicacao.formatar()
	return nil
}

func (publicacao *Publicacao) validar() error {
	if publicacao.Titulo == "" {
		return errors.New("o título é obrigatório")
	}
return nil}

// formatar ajusta os campos da publicação para um formato padrão.
// formatar adjusts the publication fields to a standard format.
func (publicacao *Publicacao) formatar() {
	publicacao.Titulo = strings.TrimSpace(publicacao.Titulo)
	publicacao.Conteudo = strings.TrimSpace(publicacao.Conteudo)
}