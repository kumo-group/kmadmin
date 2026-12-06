package config

type Email struct {
	To          string `mapstructure:"to" json:"to" yaml:"to"`                               // Recipients, separated by commas
	From        string `mapstructure:"from" json:"from" yaml:"from"`                         // Sender email address
	Host        string `mapstructure:"host" json:"host" yaml:"host"`                         // SMTP server address, e.g. smtp.qq.com
	Secret      string `mapstructure:"secret" json:"secret" yaml:"secret"`                   // SMTP authentication secret or app password
	Nickname    string `mapstructure:"nickname" json:"nickname" yaml:"nickname"`             // Sender display name
	Port        int    `mapstructure:"port" json:"port" yaml:"port"`                         // SMTP server port, commonly 465
	IsSSL       bool   `mapstructure:"is-ssl" json:"is-ssl" yaml:"is-ssl"`                   // Whether to enable SSL
	IsLoginAuth bool   `mapstructure:"is-loginauth" json:"is-loginauth" yaml:"is-loginauth"` // Whether to use LoginAuth authentication (for servers such as IBM and Microsoft)
}
