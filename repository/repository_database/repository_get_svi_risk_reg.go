package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSviRiskRegRepository(limit, offset int) (res []entity.SviRiskReg, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SviRiskReg{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
