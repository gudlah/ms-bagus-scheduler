package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertDtmRoleSkillToolsRepository(data []entity.DtmRoleSkillTools) error {
	return repository.Database.Create(&data).Error
}
