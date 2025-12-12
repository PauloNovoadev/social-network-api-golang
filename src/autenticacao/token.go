package autenticacao

import (
	"errors"
	"net/http"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
	"trabalho_2.0/src/config"
)



func GerarToken(usuarioID uint64) (string, error) {
	permissoes := jwt.MapClaims{
		"id": usuarioID,
		"exp": time.Now().Add(time.Hour * 8).Unix(),
		"authorized": true,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, permissoes)
	return token.SignedString(config.SecretKey)
}

func ExtrairUsuarioID(r *http.Request) (uint64, error){
	token, erro := ValidarToken(r)
	if erro != nil {
		return 0, erro
	}
	if claims , ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		id, ok := claims["id"].(float64)
		if !ok {
			return 0, errors.New("ID do usuário inválido no token")
		}
		return uint64(id), nil
	}
	return 0, errors.New("token inválido")
}
