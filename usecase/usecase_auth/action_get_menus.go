package usecase_auth

import "ms-bagus-scheduler/models/dto"

func (usecase *AuthUsecaseImpl) GetMenusAction(kosong interface{}, userId string, menuTypeId int) (menus []dto.ResOutputGetMenus, err error) {
	dataMenus, err := usecase.DatabaseRepository.GetMenusRepository(userId, menuTypeId)
	if err == nil {
		panjangMenu := len(dataMenus)
		menus = make([]dto.ResOutputGetMenus, panjangMenu)

		for indexMenu, menu := range dataMenus {
			subMenus, errSubMenus := usecase.GetSubMenusAction(kosong, userId, menu.MenuId)
			if errSubMenus != nil {
				err = errSubMenus
				break
			}

			menus[indexMenu] = dto.ResOutputGetMenus{
				MenuId:       menu.MenuId,
				MenuTypeId:   menu.MenuTypeId,
				MenuName:     menu.MenuName,
				MenuHasSub:   menu.MenuHasSub,
				MenuUrl:      menu.MenuUrl,
				MenuIsActive: menu.MenuIsActive,
				SubMenus:     subMenus,
			}
		}
	}

	return
}
