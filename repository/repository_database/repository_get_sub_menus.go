package repository_database

import (
	"ms-bagus-scheduler/models/entity"
)

func (repository *DatabaseRepositoryImpl) GetSubMenusRepository(userId string, menuId int) (res []entity.SubMenus, err error) {
	querySelect := `sub_menus.sub_menu_id,
	sub_menus.menu_id,
	sub_menus.sub_menu_name,
	CONCAT(menus.menu_url, '/', sub_menus.sub_menu_url) AS sub_menu_url,
	sub_menus.sub_menu_is_active`

	err = repository.Database.
		Select(querySelect).
		Model(&entity.User{}).
		Joins("JOIN sim.sub_menu_access ON sub_menu_access.role_id = users.role_id").
		Joins("JOIN sim.sub_menus ON sub_menus.sub_menu_id = sub_menu_access.sub_menu_id and sub_menus.sub_menu_is_active = true").
		Joins("JOIN sim.menus ON menus.menu_id = sub_menus.menu_id and menus.menu_is_active = true").
		Joins("JOIN sim.menu_types ON menu_types.menu_type_id = menus.menu_type_id").
		Where("users.user_id = ? AND menus.menu_id = ?", userId, menuId).
		Scan(&res).
		Error

	return
}
