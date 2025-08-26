package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetMenusRepository(userId string, menuTypeId int) (res []entity.Menus, err error) {
	querySelect := `menus.menu_id,
	menus.menu_type_id,
	menus.menu_name,
	menus.menu_has_sub,
	menus.menu_url,
	menus.menu_is_active`

	err = repository.Database.
		Select(querySelect).
		Model(&entity.User{}).
		Joins("JOIN sim.sub_menu_access ON sub_menu_access.role_id = users.role_id").
		Joins("JOIN sim.sub_menus ON sub_menus.sub_menu_id = sub_menu_access.sub_menu_id and sub_menus.sub_menu_is_active = true").
		Joins("JOIN sim.menus ON menus.menu_id = sub_menus.menu_id and menus.menu_is_active = true").
		Where("users.user_id = ? AND menus.menu_type_id = ?", userId, menuTypeId).
		Group("menus.menu_id").
		Scan(&res).
		Error

	return
}
