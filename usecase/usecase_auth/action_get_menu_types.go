package usecase_auth

import "ms-bagus-scheduler/models/dto"

func (usecase *AuthUsecaseImpl) GetMenuTypesAction(kosong interface{}, userId string) (menuTypes []dto.ResOutputGetMenuTypes, err error) {
	dataMenuTypes, err := usecase.DatabaseRepository.GetMenuTypesRepository(userId)
	if err == nil {
		panjangMenuTypes := len(dataMenuTypes)
		menuTypes = make([]dto.ResOutputGetMenuTypes, panjangMenuTypes)

		for indexMenuType, menuType := range dataMenuTypes {
			dataMenus, errMenus := usecase.GetMenusAction(kosong, userId, menuType.MenuTypeId)
			if errMenus != nil {
				err = errMenus
				break
			}

			menuTypes[indexMenuType] = dto.ResOutputGetMenuTypes{
				MenuTypeId:   menuType.MenuTypeId,
				MenuTypeName: menuType.MenuTypeName,
				Menus:        dataMenus,
			}
		}
	}

	return
}
