package utils

import "golang.org/x/crypto/bcrypt"

const COST = 12

func HashPassword(password string) (string, error) {
	pass, err := bcrypt.GenerateFromPassword([]byte(password), COST)

	if err != nil {
		return "", err
	}

	return string(pass), nil
}
