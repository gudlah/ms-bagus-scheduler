package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSviBastRepository(data []entity.SviBast) error {
	return repository.Database.Create(&data).Error
}
