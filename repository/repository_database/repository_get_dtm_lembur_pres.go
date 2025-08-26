package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetDtmLemburPresRepository(limit, offset int) (res []entity.DtmLemburPres, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.DtmLemburPres{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
