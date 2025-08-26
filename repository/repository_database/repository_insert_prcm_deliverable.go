package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertPrcmDeliverableRepository(data []entity.PrcmDeliverable) error {
	return repository.Database.Create(&data).Error
}
