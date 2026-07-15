package main

import (
	"ap_daemon/internal/localenv"
	"ap_daemon/internal/networking"
	"log"
)

func main() {
	le := localenv.DefineEnv()

	ok := false
	for _, ifaces := range le.Interfaces {
		ok = len(ifaces) > 0 || ok
	}

	if !ok {
		log.Fatalln("interfaces not defined at APD_WIFI_INTERFACES, APD_ETHERNET_INTERFACES")
	}

	networking.CheckAndRunAP(le.Interfaces, le.ApStartScript)
}
