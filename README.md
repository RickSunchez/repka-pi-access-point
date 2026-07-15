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
