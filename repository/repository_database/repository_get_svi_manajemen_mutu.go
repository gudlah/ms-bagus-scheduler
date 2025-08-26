package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSviManajemenMutuRepository(limit, offset int) (res []entity.SviManajemenMutu, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.SviManajemenMutu{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
