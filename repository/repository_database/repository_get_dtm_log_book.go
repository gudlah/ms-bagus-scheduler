package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetDtmLogBookRepository(limit, offset int) (res []entity.DtmLogBook, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.DtmLogBook{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
