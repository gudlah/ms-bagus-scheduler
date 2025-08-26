package usecase_dashboard

import (
	"fmt"
	"ms-bagus-scheduler/helpers"
	"ms-bagus-scheduler/models/dto"
	"strings"
)

func (usecase *DashboardUsecaseImpl) GetDataDashboardUsecase(kosong interface{}, userId string) (httpCode int, res dto.Res) {
	dataMenuTypes, err := usecase.DatabaseRepository.GetMenuTypesRepository(userId)
	if err != nil {
		httpCode, res = helpers.ResGeneralSystemError(kosong)
		return
	} else {
		resOutput := make([]dto.ResOutputGetDataDashboard, len(dataMenuTypes))
		var totalErrorMenus int
		for indexMenuType, menuType := range dataMenuTypes {
			dataMenus, err := usecase.GetMenusAction(kosong, userId, menuType.MenuTypeId)
			if err != nil {
				totalErrorMenus += 1
			} else {
				calonResOutput := dto.ResOutputGetDataDashboard{
					MenuTypeName: menuType.MenuTypeName,
					Menus:        dataMenus,
				}
				resOutput[indexMenuType] = calonResOutput
			}
		}

		if totalErrorMenus > 1 {
			httpCode, res = helpers.ResGeneralSystemError(kosong)
		} else {
			httpCode, res = helpers.ResSuccess(true, "0000", "Successfully", resOutput)
		}
	}

	return
}

func (usecase *DashboardUsecaseImpl) GetMenusAction(kosong interface{}, userId string, menuTypeId int) (res []dto.MenusResOutputGetDataDashboard, err error) {
	dataMenus, err := usecase.DatabaseRepository.GetMenusRepository(userId, menuTypeId)
	if err == nil {
		for _, menu := range dataMenus {
			dataSubMenus, errSubMenus := usecase.GetSubMenusAction(kosong, userId, menu.MenuName, menu.MenuId)
			if errSubMenus != nil {
				err = errSubMenus
				break
			} else {
				calonRes := dto.MenusResOutputGetDataDashboard{
					MenuName: menu.MenuName,
					SubMenus: dataSubMenus,
				}
				res = append(res, calonRes)
			}
		}
	}

	return
}

func (usecase *DashboardUsecaseImpl) GetSubMenusAction(kosong interface{}, userId, menuName string, menuId int) (res []dto.SubMenusResOutputGetDataDashboard, err error) {
	dataSubMenus, err := usecase.DatabaseRepository.GetSubMenusRepository(userId, menuId)

	if err == nil && len(dataSubMenus) > 0 {
		for _, subMenu := range dataSubMenus {

			var subMenuName string
			switch subMenu.SubMenuName {
			case "Risk Register":
				subMenuName = "Risk_Reg"
			case "Logbook":
				subMenuName = "Log_book"
			default:
				subMenuName = strings.ReplaceAll(subMenu.SubMenuName, " ", "_")
			}

			namaTabel := fmt.Sprintf("sim.%s_%s", menuName, subMenuName)

			jumlahData, errJumlahData := usecase.DatabaseRepository.GetCountTabelRepository(namaTabel)
			if errJumlahData != nil {
				err = errJumlahData
				break
			} else {
				calonData := dto.SubMenusResOutputGetDataDashboard{
					SubMenuName: subMenu.SubMenuName,
					TotalData:   int(jumlahData),
				}
				res = append(res, calonData)
			}
		}
	} else {
		res = make([]dto.SubMenusResOutputGetDataDashboard, 0)
	}

	return
}
