package dto

type ResOutputGetDataDashboard struct {
	MenuTypeName string                           `json:"menuTypeName"`
	Menus        []MenusResOutputGetDataDashboard `json:"menus"`
}
type MenusResOutputGetDataDashboard struct {
	MenuName string                              `json:"menuName"`
	SubMenus []SubMenusResOutputGetDataDashboard `json:"subMenus"`
}

type SubMenusResOutputGetDataDashboard struct {
	SubMenuName string `json:"subMenuName"`
	TotalData   int    `json:"totalData"`
}
