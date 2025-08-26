package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository DatabaseRepositoryImpl) GetSviRiskRegPaginationRepository() (int, error) {
	var result int64

	err := repository.Database.
		Select("id").
		Model(&entity.SviRiskReg{}).
		Count(&result).
		Error

	return int(result), err
}
