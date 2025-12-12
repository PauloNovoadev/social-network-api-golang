package respostas

import (
	"encoding/json"
	"log"
	"net/http"
)

func JsonReq(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	w.Header().Set("Content-Type", "application/json")
	if data != nil {
	if erro := json.NewEncoder(w).Encode(data); erro != nil {
		log.Fatal(erro)
	}}
}

func Errojson (w http.ResponseWriter, status int, erro error) {
	JsonReq(w, status, struct{
		Erro string `json:"erro"`
	}{
		Erro: erro.Error(),
	})
    
}
	