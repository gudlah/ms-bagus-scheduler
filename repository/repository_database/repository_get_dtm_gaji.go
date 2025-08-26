package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetDtmGajiRepository(limit, offset int) (res []entity.DtmGaji, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.DtmGaji{}).
		Order("created_at DESC, nama ASC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
