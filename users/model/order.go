package model

import (
	"gorm.io/gorm"
	"zgw/ks/e-commerce/users/users"
)

type Orders struct {
	gorm.Model
	OrdersNo   string  `gorm:"type:varchar(40);not null;comment:订单号"`
	UserId     int64   `gorm:"type:int;not null;comment:用户ID"`
	ProductId  int64   `gorm:"type:int;not null;comment:商品ID"`
	Total      float32 `gorm:"type:float(10,2);not null;comment:总金额"`
	Status     int     `gorm:";default:1;default:1;not null;comment:状态(1:待支付,2:待发货,3:待收货,4:待评价,5:已完成,6:已取消)"`
	Idempotent string  `gorm:"type:varchar(40);default:'';unique;comment:幂等"`
}

func (o *Orders) FindOrderByMessage(db *gorm.DB, no string) error {
	return db.Where("orders_no = ?", no).Limit(1).Find(o).Error
}

func (o *Orders) OrderList(db *gorm.DB, status int64, list []*users.OrderList) []*users.OrderList {
	/*
		SELECT   product_id,   quantity FROM   orders   LEFT JOIN order_items ON orders.id = order_items.orders_id
	*/
	tx := db.Debug().Model(&Orders{}).
		Select("`orders`.`id`",
			"`orders`.`orders_no`",
			"`orders`.`user_id`",
			"`orders`.`product_id`",
			"`orders`.`total`",
			"`orders`.`status`",
			"`orders`.`idempotent`",
			"order_items.product_name AS product_name",
			"order_items.quantity",
			"order_items.price",
			"order_items.amount").
		Joins("LEFT JOIN order_items ON orders.id = order_items.orders_id")
	if status == 1 {
		tx = tx.Where("status = ?", status)
	}
	if status == 3 {
		tx = tx.Where("status = ?", status)
	}
	if status == 5 {
		tx = tx.Where("status = ?", status)
	}
	tx.Find(&list)
	return list
}

type OrderItem struct {
	gorm.Model
	OrdersId    int64   `gorm:"type:int;not null;comment:订单ID"`
	ProductName string  `gorm:"type:varchar(50);not null;comment:商品名称"`
	Quantity    int64   `gorm:"type:int;not null;comment:数量"`
	Price       float32 `gorm:"type:float(10,2);not null;comment:单价"`
	Amount      float32 `gorm:"type:float(10,2);not null;comment:小计"`
}
