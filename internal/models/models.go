package models

import "strings"

type NetInterfaces []string

func NewNetInterface(length int) NetInterfaces {
	return make(NetInterfaces, length)
}

func (ni *NetInterfaces) IsSuitable(interfaceName string) bool {
	for _, name := range *ni {
		if strings.HasPrefix(interfaceName, name) {
			return true
		}
	}

	return false
}
