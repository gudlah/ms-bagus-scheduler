package repository_database

func (repository *DatabaseRepositoryImpl) GetCountTabelRepository(namaTabel string) (jumlah int64, err error) {
	err = repository.
		Database.
		Table(namaTabel).
		Count(&jumlah).
		Error

	return
}
