package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetHrfinRekeningRepository(limit, offset int) (res []entity.HrfinRekening, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.HrfinRekening{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
