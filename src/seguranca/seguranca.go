package seguranca

import "golang.org/x/crypto/bcrypt"

func HashSenha(senha string) ([]byte, error) { 
	return bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
}

func Verificacao(senhaHash string, senha string) error{
	return bcrypt.CompareHashAndPassword([]byte(senhaHash), []byte(senha))
}

