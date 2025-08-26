package config

import (
	"fmt"
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"

	_ "github.com/lib/pq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func DatabaseInit(dbConfig dto.DatabaseConfig) (database *gorm.DB) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s dbname=%s password=%s sslmode=%s", dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Name, dbConfig.Password, dbConfig.SslMode)
	database, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   dbConfig.Schema + ".", // schema name
			SingularTable: true,
		}})
	helpers.PanicIfError(err)
	return
}
