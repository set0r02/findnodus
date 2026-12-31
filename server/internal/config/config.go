package config

import "os"

type Config struct {
	Addr      string
	DataPath  string
	AdminUser string
	AdminPass string
}

func Load() Config {
	addr := os.Getenv("FINDNODUS_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	dataPath := os.Getenv("FINDNODUS_DATA")
	if dataPath == "" {
		dataPath = "data/findnodus_devices.json"
	}
	adminUser := os.Getenv("FINDNODUS_ADMIN_USER")
	if adminUser == "" {
		adminUser = "admin"
	}
	adminPass := os.Getenv("FINDNODUS_ADMIN_PASS")
	if adminPass == "" {
		adminPass = "admin"
	}
	return Config{
		Addr:      addr,
		DataPath:  dataPath,
		AdminUser: adminUser,
		AdminPass: adminPass,
	}
}
