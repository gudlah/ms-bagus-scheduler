package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetDtmKontrakTalenRepository(limit, offset int) (res []entity.DtmKontrakTalent, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.DtmKontrakTalent{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
