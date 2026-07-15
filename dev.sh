#!/bin/bash

export APD_WIFI_INTERFACES="eth"
export APD_ETHERNET_INTERFACES="wlan"
export APD_AP_DAEMON="/root/apps/ap/ap_bin"
export APD_AP_START_SCRIPT="/Users/nikitakiselev/Projects/golang/AP_daemon/as_string.sh"

go run ./cmd/main.go
