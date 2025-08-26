package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviBastRepository(data []entity.SviBast) error {
	return repository.Database.Create(&data).Error
}
