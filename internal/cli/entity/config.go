package entity

type Config struct {
	TCPPort     string `json:"tpc_port"`
	LogFilePath string `json:"log_path"`
	Debug       bool   `json:"debug"`
	MTU         int    `json:"mtu"`
}
