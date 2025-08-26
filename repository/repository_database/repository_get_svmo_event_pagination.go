package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository DatabaseRepositoryImpl) GetSvmoEventPaginationRepository() (int, error) {
	var result int64

	err := repository.Database.
		Select("id").
		Model(&entity.SvmoEvent{}).
		Count(&result).
		Error

	return int(result), err
}
