package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	StrConexao = ""
	Porta      = 0
	SecretKey []byte
)

func Carregar() {

	var error error
	if error = godotenv.Load(); error != nil {
		log.Fatal(error)
	}
	
Porta, error = strconv.Atoi(os.Getenv("API_PORTA"))
	if error != nil {
		Porta=5000
	}

	StrConexao = fmt.Sprintf("%s:%s@/%s?charset=utf8&parseTime=True&loc=Local",
		os.Getenv("DB_USUARIO"),
		os.Getenv("DB_SENHA"),
		os.Getenv("DB_BANCO"))

	SecretKey = []byte(os.Getenv("SECRET_KEY"))
}