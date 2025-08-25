package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviSalesRepository(data []entity.SviSales) error {
	return repository.Database.Create(&data).Error
}
