#!/bin/bash

$APD_AP_DAEMON

ip monitor address | while read -r line; do
    if echo "$line" | grep -qE "inet.*(eth|wlan)"; then
        $APD_AP_DAEMON
    fi
done
