package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviSalesRepository(data []entity.SviSales) error {
	return repository.Database.Create(&data).Error
}
