package dto

type ResOutputGetMenuTypes struct {
	MenuTypeId   int                 `json:"menu_type_id"`
	MenuTypeName string              `json:"menu_type_name"`
	Menus        []ResOutputGetMenus `json:"menus"`
}
