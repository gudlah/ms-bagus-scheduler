package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviRiskRegRepository(data []entity.SviRiskReg) error {
	return repository.Database.Create(&data).Error
}
