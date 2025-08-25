package entity

type User struct {
	UserId           string `gorm:"column:user_id" json:"userId"`
	UserEmail        string `gorm:"column:user_email" json:"userEmail"`
	UserPassword     string `gorm:"column:user_password" json:"userPassword"`
	RoleId           string `gorm:"column:role_id" json:"roleId"`
	UserStatusId     int    `gorm:"column:user_status_id" json:"userStatusId"`
	UserPhotoProfile string `gorm:"column:user_photo_profile" json:"userPhotoProfile"`
	CreatedAt        string `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt        string `gorm:"column:updated_at" json:"updatedAt"`
	DeletedAt        string `gorm:"column:deleted_at" json:"deletedAt"`
}

func (User) TableName() string {
	return "sim.users"
}
