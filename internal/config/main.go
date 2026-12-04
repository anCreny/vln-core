package config

import (
	"fmt"

	"github.com/spf13/pflag"
)

// mtu, port, debug
func Init() (int, string, bool) {

	debugFlag := pflag.Bool("debug", false, "Включает вывод логов отладки.")

	mtu := pflag.Int("mtu", -1, "MTU настройка для всех подключаемых агентов.")
	port := pflag.String("port", "def", "TCP порт работы ядра.")

	pflag.Parse()

	if *mtu == -1 {
		fmt.Println("mtu не передан, будет установлен дефолтный - 1400")
		m := DefaultMTU
		mtu = &m
	}

	if *port == "def" {
		fmt.Println("port не передан, будет установлен дефолтный - 9090")
		p := DefaultPort
		port = &p
	}

	return *mtu, *port, *debugFlag
}
