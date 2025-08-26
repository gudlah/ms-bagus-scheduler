package main

import (
	"ms-bagus-scheduler/app"
	"ms-bagus-scheduler/config"
	"ms-bagus-scheduler/routes"
	"os"
)

func main() {
	os.Setenv("TZ", "Asia/Jakarta")
	konfigurasi, validatorInit, databaseInit, secretKey := config.MainInit()

	repositoryApp := app.RepositoryApp(konfigurasi, databaseInit)
	usecaseApp := app.UsecaseApp(konfigurasi, repositoryApp, secretKey)
	deliveryApp := app.DeliveryApp(validatorInit, usecaseApp)

	routes.
		Routes(deliveryApp).
		Run(konfigurasi.ServiceHost + ":" + konfigurasi.ServicePort)
}
