package pkg

import (
	"fmt"
	"time"
	"zgw/ks/e-commerce/users/configs"
)

func CreateStock() {
	ticker := time.NewTicker(time.Second * 10)

	defer ticker.Stop()
	for {
		<-ticker.C
		fmt.Println("创建库存")
		row, _ := configs.DB.Raw("SELECT   product_id,   quantity FROM   orders   LEFT JOIN order_items ON orders.id = order_items.orders_id WHERE   orders.`status` = 1   AND DATE_SUB(NOW(), INTERVAL 30 MINUTE)").Rows()

		var productID int
		var quantity int
		for row.Next() {
			row.Scan(&productID, &quantity)
			fmt.Println(productID, quantity)

			fmt.Println("更新库存")
			configs.DB.Exec("UPDATE products SET stock = stock - ? WHERE id = ?", quantity, productID)
			configs.DB.Exec("UPDATE orders SET status = 6 WHERE id = ?", productID)

		}

		row.Close()
		fmt.Println("更新库存完成")

	}
}
