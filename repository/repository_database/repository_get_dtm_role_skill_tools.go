package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetDtmRoleSkillToolsRepository(limit, offset int) (res []entity.DtmRoleSkillTools, err error) {
	err = repository.Database.
		Select("*").
		Model(&entity.DtmRoleSkillTools{}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Scan(&res).
		Error

	return
}
