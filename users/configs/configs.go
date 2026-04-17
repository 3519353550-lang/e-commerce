package configs

type NaCos struct {
	Host      string
	Port      int
	Namespace string
	Group     string
	DataId    string
	Username  string
	Password  string
}

type Config struct {
	Mysql struct {
		Host     string `json:"Host"`
		Port     int    `json:"Port"`
		User     string `json:"User"`
		Password string `json:"Password"`
		Database string `json:"Database"`
	} `json:"mysql"`
	Redis struct {
		Host     string `json:"Host"`
		Port     int    `json:"Port"`
		Password string `json:"Password"`
		Database int    `json:"Database"`
	} `json:"Redis"`

	QiNiuYun struct {
		AccessKey string `json:"AccessKey"`
		SecretKey string `json:"SecretKey"`
		Bucket    string `json:"Bucket"`
		Url       string `json:"Url"`
	} `json:"QiNiuYun"`

	SendSms struct {
		Account  string `json:"Account"`
		Password string `json:"Password"`
	} `json:"SendSms"`
	Elastic struct {
		Host string `json:"Host"`
	} `json:"Elastic"`
	AilPay struct {
		AppId      string `json:"AppId"`
		PrivateKey string `json:"PrivateKey"`
		NotifyUrl  string `json:"NotifyUrl"`
		ReturnUrl  string `json:"ReturnUrl"`
	} `json:"AilPay"`
}
