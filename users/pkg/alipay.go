package pkg

import (
	"fmt"
	"github.com/smartwalle/alipay/v3"
	"strconv"
	"zgw/ks/e-commerce/users/configs"
)

func AliPay(no string, total float64) string {

	aliPays := configs.Conf.AilPay
	//var privateKey = aliPays.PrivateKey
	client, err := alipay.New("9021000157679171", "MIIEpAIBAAKCAQEAnSCbsAglKqf0QXcN1/38g/H1h9RNaLb9GGx++hL34Sc8vBW5dTQAOBTaHBgV2zZkiiW973PeJQaSt49py8Dkiq4g7MCXZs0PNICd2nYPKW4mExexGrd1Jv4XhwnS12DVfsIrOP9ftUiWl8st0hHkXZMLyt3s0xZsGAdGZ8YuX3m3lKSNHCiiR8fOpuuU7u1FSourDt8VnGdhmL2/+O9iBn/wClYYGdjD7t/dzMtEufciBwUi7Y8fW5mC4gzB/h+xToQBdV9sUvdaswkNNG/Nrx8UC04BvaF+hTB0z08yrHEMM5dRsACPkzAZgZcT8vihgsSt0gEgpTnHDImHM5t/NwIDAQABAoIBAAvRRQRTSIBRy3QVASyKhLBjxUSm+f9zK8vndRFX1d7QNagrthwTgiS1pMXSJeqrx5oARq24uC9utCAsIBfb9RRdDkrgHUL1Dzyyo6ynjnJeP2zWLlLFE4GQQLK+UWYzeTskXV3XDxqyT+kwtcyD3foPsiZa1JH3sL+J5IivhhNWFQYFxYv67jC6123RiKYSpkW4K+G1bJaKqqS0IZVDaMx60Y8TBa8sRUT6mTPF6HNfw/7Obr8ZLT5gbuK/hLeBtbrZS9mphZ89gRQg2tYMDnk173QKvhi8AyLWzNbp/4OeoS1DPNPkbBKMTPgVsy4PbOkOFDAawCM+WJNi/CoQpPECgYEAypJ2qKYig2r7TSiIUg53WHskbfc/P/gFl9l+95j/xfZd2FHrIXoOidNVPOYieNo45CWon3hRbypqJgMvk/z6+pQP7Qxpzg4KysLcOmgWqorVwdRfBkGG7GFuoCemlh5Phmg7Okz7EqEh2EZfluiPyeid43LN8lkaT0T1RCzjM78CgYEAxpG+xL13E2bmJ5uG0G1MuH1sPs/8lFvClwlseQuxl89VxLrUJj2hYZEv1RQz7ORAHkXJSzvn6/GGwo4HOZXRf2LIFAxwfNV1qSWfS6lzpnpTXM+eoLmk4x40AYs0j5c2aX54fxlpurNmUGCGa3JAzMYx8chts6xWh/Iw0yZ2sokCgYEAruh10jrYtBZMdBvaUNeyztBM7TI+B7LUyX9/dLRDrJ+D+kMJPfeQ1AqIn7Op8iWiV8P4a/FMhyrdSoMXsrUN1AzCD5DXTparVNWZqEi1wX1tAhaoEdPEdxfNmDWETjxPuCMJeNZ9N2GvwnlJEhkuBk12/qvjDS1IXUeSatJDPysCgYEAiS5POOQby4+fGWXc8UlRY3NiwNI3kNcDzAx6n/VwL4zRmCPqRLD3OMxw2ygl51aY5VEZC5zLULl/fBFa9HGIVhUMXK1rWRKvQrf3IPJkL3L6/HeDA069lxpam2ZsXXb95Eu3Ozd3T8B4wrasprY8Bjw2bO8muqYo8apkCLvd7OECgYBSsyDpKAC3xqzTuEWT4acwfRwmS6kB0Gkl7rBdXkqGBN7w+rQWqRSZAauljugeVtSTGUeeb+bu9AezIVNzEHm4kqrVWChufl6M5tDGojwRbj6gZZxvJ9KO/kjMcUkDe9M/bfNMWVVvQqQq9C8RIScLOIoO09oY29J6NnzD1X4mOQ==", false)
	if err != nil {
		return ""
	}

	var p = alipay.TradePagePay{}
	p.NotifyURL = aliPays.NotifyUrl
	p.ReturnURL = "http://aff79b3.r35.cpolar.top/notify/pqy"
	p.Subject = "标题"
	p.OutTradeNo = no
	p.TotalAmount = strconv.FormatFloat(total, 'f', 2, 64)
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"

	url, err := client.TradePagePay(p)
	if err != nil {
		return ""
	}

	// 这个 payURL 即是用于打开支付宝支付页面的 URL，可将输出的内容复制，到浏览器中访问该 URL 即可打开支付页面。
	var payURL = url.String()
	fmt.Println(payURL)
	return payURL
}
