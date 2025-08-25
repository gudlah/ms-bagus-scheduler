package helpers

import (
	"golang.org/x/crypto/bcrypt"
)

func HashBcrypt(teks string) (hasil string) {
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(teks), bcrypt.DefaultCost)
	hasil = string(hashedPassword)
	return
}
