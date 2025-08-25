package repository_database

import (
	"ms-sv-sim/models/entity"
)

func (repository *DatabaseRepositoryImpl) UpdateDtmGajiRepository(id int, data entity.DtmGaji) (err error) {
	err = repository.Database.
		Model(&entity.DtmGaji{}).
		Where("id = ?", id).
		Updates(data).
		Error

	return
}
