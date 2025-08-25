package entity

type Menus struct {
	MenuId       int    `gorm:"column:menu_id;primaryKey;autoIncrement;not null" json:"menu_id"`
	MenuTypeId   int    `gorm:"column:menu_type_id;not null" json:"menu_type_id"`
	MenuName     string `gorm:"column:menu_name;not null" json:"menu_name"`
	MenuHasSub   bool   `gorm:"column:menu_has_sub;not null" json:"menu_has_sub"`
	MenuUrl      string `gorm:"column:menu_url" json:"menu_url"`
	MenuIsActive bool   `gorm:"column:menu_is_active;not null" json:"menu_is_active"`
}

func (Menus) TableName() string {
	return "sim.menus"
}
