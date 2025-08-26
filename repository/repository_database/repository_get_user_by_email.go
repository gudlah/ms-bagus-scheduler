package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetUserByEmailRepository(email string) (res entity.User, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.User{}).
		Where("users.user_email = ?", email).
		Scan(&res).
		Error

	return
}
