package entity

type MenuTypes struct {
	MenuTypeId   int    `gorm:"column:menu_type_id;primaryKey;autoIncrement;not null" json:"menu_type_id"`
	MenuTypeName string `gorm:"column:menu_type_name;not null" json:"menu_type_name"`
}

func (MenuTypes) TableName() string {
	return "sim.menu_types"
}
