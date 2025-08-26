package app

import (
	"ms-bagus-scheduler/models/dto"
	"ms-bagus-scheduler/repository/repository_database"

	"gorm.io/gorm"
)

type RepositoryAppResult struct {
	DatabaseRepository repository_database.DatabaseRepository
}

func RepositoryApp(konfigurasi dto.ServerConfig, databaseInit *gorm.DB) (result RepositoryAppResult) {
	result = RepositoryAppResult{
		DatabaseRepository: repository_database.NewDatabaseRepository(databaseInit, konfigurasi.Database.MinuteQueryFail),
	}

	return
}
