package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertSvmoCheckOpsRepository(data []entity.SvmoCheckOps) error {
	return repository.Database.Create(&data).Error
}
