package networking

import (
	"ap_daemon/internal/models"
	"log"
	"net"
	"os/exec"
)

func CheckAndRunAP(suitableInterfaces map[int]models.NetInterfaces, apStartScript string) {
	if ConnectionExists(suitableInterfaces) {
		return
	}

	log.Println("no connection found, starting AP")

	cmd := exec.Command(apStartScript)
	if err := cmd.Run(); err != nil {
		log.Printf("failed to start AP: %v", err)
		return
	}

	log.Println("AP started successfully")
}

func ConnectionExists(suitableInterfaces map[int]models.NetInterfaces) bool {
	ifaces, err := net.Interfaces()
	if err != nil {
		log.Fatalf("coudn't get interfaces: %v\n", err)
	}

	for _, iface := range ifaces {
		ok := false
		for _, ni := range suitableInterfaces {
			ok = ok || ni.IsSuitable(iface.Name)
		}
		if !ok {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			log.Printf("coudn't get addrs: %v\n", err)
			continue
		}

		if len(addrs) == 0 {
			continue
		}

		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			if ipnet.IP.To4() == nil {
				continue
			}

			return true
		}
	}

	return false
}
