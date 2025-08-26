package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetPrcmDeliverableRepository(limit, offset int) (res []entity.PrcmDeliverable, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.PrcmDeliverable{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
