package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSvmoEventRepository(data []entity.SvmoEvent) error {
	return repository.Database.Create(&data).Error
}
