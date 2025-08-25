package dto

type DatabaseConfig struct {
	Name            string `env:"DB_NAME" default:"credit_card"`
	Host            string `env:"DB_HOST" default:"localhost"`
	Schema          string `env:"DB_SCHEMA" default:"postgres"`
	Port            int    `env:"DB_PORT" default:"5432"`
	User            string `env:"DB_USER" default:"postgres"`
	Password        string `env:"DB_PASSWORD" default:""`
	SslMode         string `env:"DB_SSL_MODE" default:"disable"`
	MinuteQueryFail int    `env:"MINUTE_QUERY_FAIL" default:"10"`
}
