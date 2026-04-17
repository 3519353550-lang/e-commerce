package model

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	Name  string  `gorm:"type:varchar(30);not null;comment:商品名称"`
	Price float64 `gorm:"type:decimal(10,2);not null;comment:商品价格"`
	Stock int64   `gorm:"type:int(11);not null;default:0;comment:商品库存"`
	Image string  `gorm:"type:varchar(180);comment:商品图片url"`
	Types int64   `gorm:"type:int(11);not null;default:0;comment:商品类型"`
}

func (p *Product) AddProduct(db *gorm.DB) error {
	return db.Create(p).Error
}

func (p *Product) FindProductById(db *gorm.DB, id int64) error {
	return db.Where("id = ?", id).Limit(1).Find(p).Error
}
