package usecase_auth

import "ms-bagus-scheduler/models/dto"

func (usecase *AuthUsecaseImpl) GetSubMenusAction(kosong interface{}, userId string, menuId int) (subMenus []dto.ResOutputGetSubMenu, err error) {
	dataSubMenus, err := usecase.DatabaseRepository.GetSubMenusRepository(userId, menuId)

	if err == nil {
		panjangData := len(dataSubMenus)
		subMenus = make([]dto.ResOutputGetSubMenu, panjangData)

		for indexSubMenu, subMenu := range dataSubMenus {
			subMenus[indexSubMenu] = dto.ResOutputGetSubMenu{
				SubMenuId:       subMenu.SubMenuId,
				MenuId:          subMenu.MenuId,
				SubMenuName:     subMenu.SubMenuName,
				SubMenuUrl:      subMenu.SubMenuUrl,
				SubMenuIsActive: subMenu.SubMenuIsActive,
			}
		}
	}

	return
}
