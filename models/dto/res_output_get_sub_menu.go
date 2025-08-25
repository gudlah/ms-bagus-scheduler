package dto

type ResOutputGetSubMenu struct {
	SubMenuId       int    `json:"subMenuId"`
	MenuId          int    `json:"menuId"`
	SubMenuName     string `json:"subMenuName"`
	SubMenuUrl      string `json:"subMenuUrl"`
	SubMenuIsActive bool   `json:"subMenuIsActive"`
}
