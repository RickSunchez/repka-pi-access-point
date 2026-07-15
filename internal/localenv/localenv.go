package localenv

import (
	"ap_daemon/internal/consts"
	"ap_daemon/internal/files"
	"ap_daemon/internal/models"
	"log"
	"os"
	"strings"
)

type LocalEnv struct {
	Interfaces    map[int]models.NetInterfaces
	ApStartScript string
}

func DefineEnv() *LocalEnv {
	env := LocalEnv{}

	env.ApStartScript = loadNonEmptyEnv("APD_AP_START_SCRIPT")
	if !files.PathExists(env.ApStartScript) {
		log.Fatalf("path not exists: %s", env.ApStartScript)
	}

	if !files.IsExecutable(env.ApStartScript) {
		log.Fatalf("path not executable: %s", env.ApStartScript)
	}

	env.Interfaces = make(map[int]models.NetInterfaces, 2)
	env.Interfaces[consts.EthernetInterface] = loadCommaSeparatedEnvList("APD_ETHERNET_INTERFACES")
	env.Interfaces[consts.WifiInterface] = loadCommaSeparatedEnvList("APD_WIFI_INTERFACES")

	return &env
}

func loadNonEmptyEnv(key string) string {
	value := os.Getenv(key)
	if len(value) == 0 {
		log.Fatalf("variable not defined: %s\n", key)
	}

	return value
}

func loadCommaSeparatedEnvList(key string) models.NetInterfaces {
	value := os.Getenv(key)
	if len(value) == 0 {
		return models.NewNetInterface(0)
	}

	values := strings.Split(value, ",")
	result := models.NewNetInterface(len(values))
	for i, val := range values {
		result[i] = strings.TrimSpace(val)
	}

	return result
}
