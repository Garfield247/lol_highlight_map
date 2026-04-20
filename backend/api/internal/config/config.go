// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf

	// MySQL 连接串，例如：
	// root:admin123@tcp(127.0.0.1:3306)/lol_highlight?charset=utf8mb4&parseTime=True&loc=Local
	DataSource string
}
