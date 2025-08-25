package repository_database

import "ms-sv-sim/models/entity"

func (repository *DatabaseRepositoryImpl) InsertHrfinAsetDiTalentRepository(data []entity.HrfinAsetDiTalent) error {
	return repository.Database.Create(&data).Error
}
