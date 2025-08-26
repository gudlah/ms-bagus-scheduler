package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetHrfinAsetDiTalentRepository(limit, offset int) (res []entity.HrfinAsetDiTalent, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.HrfinAsetDiTalent{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
