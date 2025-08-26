package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetUserByUserIdRepository(userId string) (res entity.User, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.User{}).
		Where("users.user_id = ?", userId).
		Scan(&res).
		Error

	return
}
