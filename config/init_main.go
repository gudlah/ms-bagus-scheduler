package config

import (
	"ms-sv-sim/helpers"
	"ms-sv-sim/models/dto"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

func MainInit() (konfigurasi dto.ServerConfig, validatorInit *validator.Validate, databaseInit *gorm.DB, secretKey dto.SecretKey) {
	secretKey, err := SecretKeyInit("ssl")
	if err != nil {
		helpers.PanicIfError(err)
	}

	konfigurasi = Config
	validatorInit = validator.New()
	databaseInit = DatabaseInit(konfigurasi.Database)

	return
}
