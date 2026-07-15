# RepkaPI Access Point

Автоматически запускает точку доступа, если ни один другой интерфейс не доступен. Для работы необходимо определить переменные окружения

| ENV | Example | Description |
| --- | --- | --- |
| `APD_WIFI_INTERFACES` | `"eth,en"` | Ключи для поиска проводных интерфейсов (`eth`, `en`) |
| `APD_ETHERNET_INTERFACES` | `"wlan"` | Ключи для поиска беспроводных интерфейсов (`wlan`, `wl`) |
| `APD_AP_START_SCRIPT` | `"/etc/ap_start.sh"` | Путь к скрипту, запускающему точку доступа |

## Compile

Компиляция для RepkaPI 3

```bash
GOOS=linux GOARCH=arm64 go build -o bin ./cmd/
```

## HOWTO

Работает в связке со скриптом, отслеживающим изменения сетевых интерфейсов

```bash
ip monitor address | while read -r line; do
    if echo "$line" | grep -qE "inet.*(eth|wlan)"; then
        /path/to/compiled/golang/bin
    fi
done
```
