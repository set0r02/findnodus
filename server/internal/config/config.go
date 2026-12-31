package config

import "os"

type Config struct {
	Addr     string
	DataPath string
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
	return Config{
		Addr:     addr,
		DataPath: dataPath,
	}
}
