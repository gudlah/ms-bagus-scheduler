package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertPrcmDeliverableRepository(data []entity.PrcmDeliverable) error {
	return repository.Database.Create(&data).Error
}
