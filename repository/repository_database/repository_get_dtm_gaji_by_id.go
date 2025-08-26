package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetDtmGajiByIdRepository(id int) (res entity.DtmGaji, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.DtmGaji{}).
		Where("id = ?", id).
		Scan(&res).
		Error

	return
}
