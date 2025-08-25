package entity

type SubMenus struct {
	SubMenuId       int    `gorm:"column:sub_menu_id;primaryKey;autoIncrement;not null" json:"sub_menu_id"`
	MenuId          int    `gorm:"column:menu_id;not null" json:"menu_id"`
	SubMenuName     string `gorm:"column:sub_menu_name;not null" json:"sub_menu_name"`
	SubMenuUrl      string `gorm:"column:sub_menu_url" json:"sub_menu_url"`
	SubMenuIsActive bool   `gorm:"column:sub_menu_is_active;not null" json:"sub_menu_is_active"`
}

func (SubMenus) TableName() string {
	return "sim.sub_menus"
}
