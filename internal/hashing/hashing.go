package hashing

import "golang.org/x/crypto/bcrypt"

func GetHash(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

func Compare(password string, hash []byte) error {
	return bcrypt.CompareHashAndPassword(hash, []byte(password))
}
