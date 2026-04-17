package logic

import (
	"context"
	"errors"
	"sync"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/model"

	"zgw/ks/e-commerce/users/internal/svc"
	"zgw/ks/e-commerce/users/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddProductLogic {
	return &AddProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddProductLogic) AddProduct(in *users.AddProductRequest) (*users.AddProductResponse, error) {
	// todo: add your logic here and delete this line
	var ws sync.WaitGroup
	product := model.Product{
		//Model: /,
		Name:  in.Name,
		Price: float64(in.Price),
		Stock: in.Stock,
		Image: in.Image,
		Types: in.Types,
	}

	if err := product.AddProduct(configs.DB); err != nil {
		return nil, errors.New("添加商品失败")
	}

	productMap := map[string]interface{}{
		"id":    product.ID,
		"name":  product.Name,
		"price": product.Price,
		"stock": product.Stock,
		"image": product.Image,
		"types": product.Types,
	}

	ws.Add(1)
	_, err := configs.Client.Index().
		Index("goods").
		BodyJson(productMap).
		Do(context.Background())
	defer ws.Done()
	if err != nil {
		return nil, errors.New("添加商品到es失败")
	}
	ws.Wait()
	return &users.AddProductResponse{
		Success: true,
	}, nil
}
