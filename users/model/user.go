package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Mobile   string `gorm:"type:varchar(11);not null;unique;comment:手机号"`
	Password string `gorm:"type:varchar(32);not null;comment:密码"`
}

func (u *User) FindUserById(db *gorm.DB, id int64) error {
	return db.Where("id = ?", id).Limit(1).First(u).Error
}
