package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"zgw/ks/e-commerce/users/RabbitMQ"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/model"
	"zgw/ks/e-commerce/users/pkg"

	"zgw/ks/e-commerce/users/internal/svc"
	"zgw/ks/e-commerce/users/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddOrdersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddOrdersLogic {
	return &AddOrdersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddOrdersLogic) AddOrders(in *users.AddOrdersRequest) (*users.AddOrdersResponse, error) {
	// todo: add your logic here and delete this line

	var ordersModel model.Orders
	var orderItemModel []model.OrderItem
	var productModel model.Product
	var userModel model.User
	var addOrder []pkg.AddOrder
	total := 0.0
	no := pkg.OrderNo()
	for _, order := range in.Orders {

		if err := userModel.FindUserById(configs.DB, order.UserId); err != nil {
			return nil, err
		}
		if userModel.ID == 0 {
			return nil, errors.New("用户不存在")
		}

		if err := productModel.FindProductById(configs.DB, order.ProductId); err != nil {
			return nil, err
		}
		if productModel.ID == 0 {
			return nil, errors.New("商品不存在")
		}
		if order.Quantity <= 0 {
			return nil, errors.New("数量数量错误")
		}
		if order.Quantity > productModel.Stock {
			return nil, errors.New("库存不足")
		}
		orderItemModel = append(orderItemModel, model.OrderItem{
			ProductName: productModel.Name,
			Quantity:    order.Quantity,
			Price:       float32(productModel.Price),
			Amount:      float32(order.Quantity) * float32(productModel.Price),
		})
		addOrder = append(addOrder, pkg.AddOrder{
			UserId:    int64(userModel.ID),
			ProductId: int64(productModel.ID),
			Quantity:  order.Quantity,
		})
		total += float64(order.Quantity) * float64(productModel.Price)
	}
	newString := uuid.NewString()
	ordersModel = model.Orders{
		OrdersNo:   no,
		UserId:     int64(userModel.ID),
		ProductId:  int64(productModel.ID),
		Total:      float32(total),
		Idempotent: newString[:35],
	}
	tx := configs.DB.Begin()
	if err := tx.Create(&ordersModel).Error; err != nil {
		tx.Rollback()
		return nil, errors.New("添加订单失败")
	}
	for i, _ := range orderItemModel {
		orderItemModel[i].OrdersId = int64(ordersModel.ID)

	}
	if err := tx.Create(&orderItemModel).Error; err != nil {
		tx.Rollback()
		return nil, errors.New("添加订单商品失败")
	}

	tx.Commit()

	ordersMap := map[string]interface{}{
		"id":       ordersModel.ID,
		"ordersNo": no,
		"Total":    total,
	}

	_, err := configs.Client.Index().
		Index("orders").
		BodyJson(ordersMap).
		Do(context.Background())

	if err != nil {
		return nil, errors.New("添加商品到es失败")
	}

	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.AddOrder)

	addOrderJson, _ := json.Marshal(addOrder)
	rabbitmq.PublishSimple(string(addOrderJson))
	fmt.Println("发送成功！")
	return &users.AddOrdersResponse{
		Success:     true,
		OrdersNo:    no,
		TotalAmount: float32(total),
	}, nil
}
