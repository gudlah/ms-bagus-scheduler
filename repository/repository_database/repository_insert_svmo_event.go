package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSvmoEventRepository(data []entity.SvmoEvent) error {
	return repository.Database.Create(&data).Error
}
