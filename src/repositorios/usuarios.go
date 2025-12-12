package repositorios

import (
	"database/sql"
	"fmt"
	"log"

	"trabalho_2.0/src/modelos"
)

type usuarios struct {
	DB *sql.DB
}

func InicializarRepositorioUsuarios(db *sql.DB) *usuarios {
	return &usuarios{db}
}

func (repositorio usuarios) Criar(usuario modelos.Usuario) (uint64, error) {
	statement, erro := repositorio.DB.Prepare("INSERT INTO usuarios (nome, nickname, email, senha) VALUES (?, ?, ?, ?)")
	if erro != nil {
		return 0, erro
	}

	defer statement.Close()

	resultado, erro := statement.Exec(usuario.Nome, usuario.Nick, usuario.Email, usuario.Senha)

	if erro != nil {
		log.Fatal(erro)
		return 0, erro
	}

	ultimoIdInserido, erro := resultado.LastInsertId()
	if erro != nil {
		return 0, erro
	}

	return uint64(ultimoIdInserido), nil
}

func (repositorio usuarios) BuscarPorNomeOuNick(nomeOuNick string) ([]modelos.Usuario, error) {
	nomeOuNick = fmt.Sprintf("%%%s%%", nomeOuNick)

	linhas, erro := repositorio.DB.Query("SELECT id, nome, nickname, email, data_criacao FROM usuarios WHERE nome LIKE ? OR nickname LIKE ?", nomeOuNick, nomeOuNick)
	if erro != nil {
		return nil, erro
	}
	defer linhas.Close()

	var usuarios []modelos.Usuario 

	for linhas.Next() {
		var usuario modelos.Usuario

		if erro := linhas.Scan(&usuario.ID, &usuario.Nome, &usuario.Nick, &usuario.Email, &usuario.Data_criacao); erro != nil {
			return nil, erro
		}
	usuarios = append(usuarios, usuario)
	}
	return usuarios, nil
}

func (repositorio usuarios) BuscarPorID(ID uint64) (modelos.Usuario, error) {
	linha, erro := repositorio.DB.Query("SELECT id, nome, nickname, email, data_criacao FROM usuarios WHERE id = ?", ID)
	if erro != nil {
		return modelos.Usuario{}, erro
	}
	defer linha.Close()

	var usuario modelos.Usuario
	if linha.Next() {
		if erro := linha.Scan(&usuario.ID, &usuario.Nome, &usuario.Nick, &usuario.Email, &usuario.Data_criacao); erro != nil {
			return modelos.Usuario{}, erro
		}
		return usuario, nil
	}

	return modelos.Usuario{}, nil
}

func (repositorios usuarios) Atualizar(ID uint64, usuario modelos.Usuario) error {
	statement, erro := repositorios.DB.Prepare("UPDATE usuarios SET nome = ?, nickname = ?, email = ? WHERE id = ?")

	if erro != nil {
		return erro 
	}
	defer statement.Close()

	_, erro = statement.Exec(usuario.Nome, usuario.Nick, usuario.Email, ID)

	if erro != nil {
		return erro
	}
	return nil}

	func (repositorios usuarios) Deletar(ID uint64) error {
		statement, erro := repositorios.DB.Prepare("DELETE FROM usuarios WHERE id = ?")
		if erro != nil {
			return erro
		}
	
		defer statement.Close()
	
		_, erro = statement.Exec(ID)
	
		if erro != nil {
			return erro
		}
		return nil}

func (repositorio usuarios) BuscarPorEmail(email string) (modelos.Usuario, error) {
	linha, erro := repositorio.DB.Query("SELECT id, nome, nickname, email, senha, data_criacao FROM usuarios WHERE email = ?", email)
	if erro != nil {
		return modelos.Usuario{}, erro
	}
	defer linha.Close()

	var usuario modelos.Usuario
	if linha.Next() {
		if erro := linha.Scan(
		&usuario.ID,
		&usuario.Nome,
		&usuario.Nick,
		&usuario.Email,
		&usuario.Senha,
		&usuario.Data_criacao,); erro != nil {
			return modelos.Usuario{}, erro
		}
		return usuario, nil
	}

	return modelos.Usuario{}, nil
}

func (repositorio usuarios) Seguir(seguidorID, seguidoID uint64) error {
	statement, erro := repositorio.DB.Prepare(
		"INSERT IGNORE INTO seguidores (seguidor_id, seguido_id) VALUES (?, ?)")

	if erro != nil {
		return erro
	}

	defer statement.Close()

	_, erro = statement.Exec(seguidorID, seguidoID)
	if erro != nil {
		return erro
	}
	return nil
}

func (repositorio usuarios) PararDeSeguir(seguidorID, seguidoID uint64) error {
	statement, erro := repositorio.DB.Prepare(
		"DELETE FROM seguidores WHERE seguidor_id = ? AND seguido_id = ?")
	
	if erro != nil {
		return erro}
	defer statement.Close()

	_, erro = statement.Exec(seguidorID, seguidoID)
	if erro != nil {
		return erro
	} 
	return nil
	}

func (repositorio usuarios) BuscarSeguidores(usuarioID uint64) ([]modelos.Usuario, error) {
	linhas, erro := repositorio.DB.Query(
		`SELECT u.id, u.nome, u.nickname, u.email, u.data_criacao 
		FROM usuarios u inner JOIN seguidores s ON u.id = s.seguidor_id 
		WHERE s.seguido_id = ?`, usuarioID)
	if erro != nil {
		return nil, erro
	}
	defer linhas.Close()
	var seguidores []modelos.Usuario

	for linhas.Next() {
		var seguidor modelos.Usuario
		if erro := linhas.Scan(
			&seguidor.ID,
			&seguidor.Nome,
			&seguidor.Nick,
			&seguidor.Email,
			&seguidor.Data_criacao,); erro != nil {
			return nil, erro
		}
		seguidores = append(seguidores, seguidor)
	}
	return seguidores, nil
}

func (repositorio usuarios) BuscarSeguindo(usuarioID uint64) ([]modelos.Usuario, error) {
	linhas, erro := repositorio.DB.Query(
		`SELECT u.id, u.nome, u.nickname, u.email, u.data_criacao
		from usuarios u inner JOIN seguidores s ON u.id = s.seguido_id
		WHERE s.seguidor_id = ?`, usuarioID)
	if erro != nil {
		return nil, erro
	}
	defer linhas.Close()

	var seguindo []modelos.Usuario
	for linhas.Next() {
		var usuario modelos.Usuario
		if erro := linhas.Scan(
			&usuario.ID,
			&usuario.Nome,
			&usuario.Nick,
			&usuario.Email,
			&usuario.Data_criacao,); erro != nil {
			return nil, erro
		}
		
		seguindo = append(seguindo, usuario)
	}
	return seguindo, nil
}

func (repositorio usuarios) BuscarSenha(usuarioID uint64) (string, error) {
	linha, erro := repositorio.DB.Query("SELECT senha FROM usuarios WHERE id = ?",
	 usuarioID)
	if erro != nil {
		return "", erro
	}
	defer linha.Close()

	var usuario modelos.Usuario
	if linha.Next() {
		if erro := linha.Scan(&usuario.Senha); erro != nil {
			return "", erro
		}
	}
	return usuario.Senha, nil}

func (repositorio usuarios) AtualizarSenha(usuarioID uint64, novaSenha string) error {
	statement, erro := repositorio.DB.Prepare("UPDATE usuarios SET senha = ? WHERE id = ?")
	if erro != nil {
		return erro
	}

	defer statement.Close()

	_, erro = statement.Exec(novaSenha, usuarioID)
	if erro != nil {
		return erro
	}
	return nil}
	