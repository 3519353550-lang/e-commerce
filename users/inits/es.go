package inits

import (
	"fmt"
	"github.com/olivere/elastic/v7"
	"zgw/ks/e-commerce/users/configs"
)

func InitES() {
	//elastics := configs.Conf.Elastic
	configs.Client, err = elastic.NewClient(elastic.SetURL("http://180.184.29.130:9200/"), elastic.SetSniff(false))
	if err != nil {
		// Handle error
		panic(err)
	}
	fmt.Println("es连接成功")
}
