package dto

type ServerConfig struct {
	GinMode                 string `env:"GIN_MODE"`
	ServiceHost             string `env:"SERVICE_HOST"`
	ServicePort             string `env:"SERVICE_PORT"`
	ExpiredHourJwt          int    `env:"EXPIRED_HOUR_JWT"`
	ExpiredDayJwtRememberMe int    `env:"EXPIRED_DAY_JWT_REMEMBER_ME"`
	Auth                    AuthConfig
	Database                DatabaseConfig
}
