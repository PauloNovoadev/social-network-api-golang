package main

import (
	"fmt"
	"log"
	"net/http"

	"trabalho_2.0/src/config"
	"trabalho_2.0/src/router"
)


func main() {
	fmt.Println("Runing!")

	config.Carregar()

	fmt.Println(config.SecretKey)

	r := router.Gerar()	
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d",config.Porta) ,r))
}
