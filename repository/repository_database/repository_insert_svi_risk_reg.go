package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviRiskRegRepository(data []entity.SviRiskReg) error {
	return repository.Database.Create(&data).Error
}
