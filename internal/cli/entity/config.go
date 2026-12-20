package entity

type Config struct {
	VirtualNetwork string `json:"virtual_network"`
	TCPPort        string `json:"tpc_port"`
	LogFilePath    string `json:"log_path"`
	Debug          bool   `json:"debug"`
	MTU            int    `json:"mtu"`
}

type CoreStatus struct {
	VirtualNetwork string
}
