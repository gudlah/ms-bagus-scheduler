package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetMenuTypesRepository(userId string) (res []entity.MenuTypes, err error) {
	querySelect := `menu_types.menu_type_id,
	menu_types.menu_type_name`

	err = repository.Database.
		Select(querySelect).
		Model(&entity.User{}).
		Joins("JOIN sim.sub_menu_access ON sub_menu_access.role_id = users.role_id").
		Joins("JOIN sim.sub_menus ON sub_menus.sub_menu_id = sub_menu_access.sub_menu_id and sub_menus.sub_menu_is_active = true").
		Joins("JOIN sim.menus ON menus.menu_id = sub_menus.menu_id and menus.menu_is_active = true").
		Joins("JOIN sim.menu_types ON menu_types.menu_type_id = menus.menu_type_id").
		Where("users.user_id = ?", userId).
		Group("menu_types.menu_type_id").
		Scan(&res).
		Error

	return
}
