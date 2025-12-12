package banco

import (
	"database/sql"

	"trabalho_2.0/src/config"
	_"github.com/go-sql-driver/mysql"
)

func Conectar() (*sql.DB,error) {
	db, erro := sql.Open("mysql", config.StrConexao)

	if erro != nil {
		return nil, erro
	}

	if erro = db.Ping(); erro != nil {
		db.Close()
		return nil, erro
	}
	return db, nil

}