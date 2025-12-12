package autenticacao

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"trabalho_2.0/src/config"
)

func ValidarToken(r *http.Request) (*jwt.Token, error) {
	tokenString := r.Header.Get("Authorization")
	if tokenString == "" {
		return nil, errors.New("token não fornecido")
	}
	parts := strings.Split(tokenString, " ")
	if len(parts) != 2 {
		return nil, errors.New("token mal formatado")
	}
	tokenString = parts[1]
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("método de assinatura inesperado")
		}
		return config.SecretKey, nil
	})
}
