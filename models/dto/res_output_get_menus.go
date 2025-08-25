package dto

type ResOutputGetMenus struct {
	MenuId       int                   `json:"menuId"`
	MenuTypeId   int                   `json:"menuTypeId"`
	MenuName     string                `json:"menuName"`
	MenuHasSub   bool                  `json:"menuHasSub"`
	MenuUrl      string                `json:"menuUrl"`
	MenuIsActive bool                  `json:"menuIsActive"`
	SubMenus     []ResOutputGetSubMenu `json:"subMenus"`
}
