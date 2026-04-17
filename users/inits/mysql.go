package inits

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"sync"
	"time"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/model"
)

var (
	err  error
	once sync.Once
)

func InitMysql() {
	CM := configs.Conf.Mysql
	// 参考 https://github.com/go-sql-driver/mysql#dsn-data-source-name 获取详情
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		CM.User,
		CM.Password,
		CM.Host,
		CM.Port,
		CM.Database)
	once.Do(func() {
		configs.DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	})
	if err != nil {
		fmt.Println("数据库连接失败")
		return
	}
	fmt.Println("数据库连接成功")

	err := configs.DB.AutoMigrate(&model.User{},
		&model.Product{},
		&model.OrderItem{},
		&model.Orders{})
	if err != nil {
		fmt.Println("数据表迁移失败")
		return
	}
	fmt.Println("数据表迁移成功")

	sqlDB, err := configs.DB.DB()

	// SetMaxIdleConns 设置空闲连接池中连接的最大数量。
	sqlDB.SetMaxIdleConns(10)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(100)

	// SetConnMaxLifetime 设置了可以重新使用连接的最大时间。
	sqlDB.SetConnMaxLifetime(time.Hour)

}
