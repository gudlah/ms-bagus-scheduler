package repository_database

import "ms-bagus-scheduler/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmRoleSkillToolsRepository(data []entity.DtmRoleSkillTools) error {
	return repository.Database.Create(&data).Error
}
