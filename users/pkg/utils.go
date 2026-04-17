package pkg

import (
	"crypto/md5"
	"fmt"
	"github.com/google/uuid"
	"time"
)

func MD5(str string) string {
	data := []byte(str)
	has := md5.Sum(data)
	return fmt.Sprintf("%x", has) //将[]byte转成16进制
}

func OrderNo() string {
	newString := uuid.NewString()
	return fmt.Sprintf("order%s%s", time.Now().Format("20060102150405"), newString[:8])
}
