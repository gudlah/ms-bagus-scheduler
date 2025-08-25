package repository_database

import (
	"ms-sv-sim/models/entity"
)

func (repository *DatabaseRepositoryImpl) DeleteDtmGajiRepository(id int) (err error) {
	err = repository.Database.
		Where("id = ?", id).
		Delete(&entity.DtmGaji{}).
		Error

	return
}
