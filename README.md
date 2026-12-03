# RedShift Desktop

Десктопный клиент RedPill Cloud для Windows (macOS — следующий этап). Тот же стек, что у Android RedShift: ядро **sing-box-lx** (AmneziaWG 2.0, XHTTP, REALITY, Trojan, Hysteria2), встроенное в приложение как Go-библиотека. Интерфейс — Wails v2 (WebView2) + HTML/CSS/JS без фреймворков.

## Что умеет 0.1.19

- Импорт подписки RedPill (`https://www.redpillcloud.ru/sub/…`, в т.ч. base64) и одиночных ссылок: `vpn://` (AmneziaWG из бота), `vless://` (REALITY / XHTTP), `trojan://`, `hy2://` / `hysteria2://`, `ss://`, `vmess://`.
- Срок и тариф подписки из заголовков `profile-info` / `subscription-userinfo`.
- Подключение через системный TUN (wintun встроен в ядро), перехват DNS, `auto_route` + `strict_route`.
- Маршрутизация: по правилам (РФ-домены и geoip-ru напрямую, блок рекламы) или весь трафик через VPN.
- Раздельное туннелирование по сайтам, как в Amnezia: «только сайты из списка через VPN» или «все, кроме списка»; у каждого режима свой список (домены, IP, подсети); поиск, добавление, удаление; импорт и экспорт в формате Amnezia (`[{"hostname","ip","ips"}]`), импорт также из текста — по сайту/IP на строку. Списки хранятся в `state.json`, в ядро уходят inline rule_set `user-sites` (домены → `domain_suffix`, IP/подсети и разрешённые IP доменов → `ip_cidr`).
- Иконка в трее: цвет по состоянию, меню (подключить/отключить, открыть, выход), крестик окна сворачивает в трей.
- Пинг TCP-серверов, проверка задержки через туннель, автообновление подписок старше 6 ч, автоподключение при запуске.
- Установщик `RedShift-Setup-<версия>.exe` (NSIS: `C:\Program Files\RedShift`, ярлыки, деинсталлятор в «Приложениях»; данные пользователя в `%APPDATA%\RedShift` при удалении сохраняются).
- Автообновление: проверка `latest.json` при запуске и раз в 6 ч, баннер «Доступна версия», скачивание только с `*.redpillcloud.ru` по https с обязательной проверкой sha256, тихая установка (`/S`) и перезапуск; если VPN был подключён — подключается снова.
- Ядро работает в службе Windows «RedShift VPN», окну права администратора не нужны. Автозапуск с Windows и подключение при загрузке.
- Раздельное туннелирование по приложениям: «мимо VPN» или «только через VPN».
- Hysteria2 с обфускацией Salamander (`obfs`, `obfs-password`).
- Журналы для диагностики: `%APPDATA%\RedShift\core.log` (ядро, `core.prev.log` — прошлое подключение), `app.log` (приложение + фоновый пульс туннеля каждые 15 с: `health: ok/SLOW/FAIL`).
- Служебные запросы самого приложения (подписка, обновления) всегда идут мимо VPN; QUIC (UDP 443) отклоняется, чтобы браузеры сразу шли по HTTPS (QUIC не помещается в туннель AWG с MTU 1280).
- AmneziaWG на Windows: ядро собирается Go ≥ 1.26.11 + патч `patches/wireguard-go-go126-empty-oob.patch` (обход golang/go#77875 — WSAEFAULT при пустом oob в WSASendMsg/WSARecvMsg).

- Автопереключение: если сервер перестал отвечать (2 провала пульса подряд), приложение параллельно проверяет до 8 других серверов во временных ядрах без TUN (сначала другой транспорт: TCP↔UDP, без дублей одного AWG-ключа) и переключается на самый быстрый рабочий; не чаще раза в 2 минуты; выключается в настройках.
- Подписка и обновления: сначала напрямую, при неудаче — через активный туннель (у части провайдеров TCP к мосту душится, а UDP-туннель через тот же мост работает).

Не входит: Ghostlane / olcRTC, вход через Telegram.

## Отличия от Android-генератора конфига

| Android (`SingBoxConfigGenerator.kt`) | Desktop (`internal/singbox`) | Почему |
|---|---|---|
| AWG в `outbounds` | AWG в `endpoints` | так требует sing-box ≥ 1.11, lx.38 иначе не принимает |
| TUN без `auto_route` (маршруты ставит VpnService) | `auto_route` + `strict_route` + `auto_detect_interface` | на ПК маршруты ставит само ядро |
| DNS-перехват только для olcRTC | `hijack-dns` всегда | иначе Windows шлёт DNS мимо туннеля |
| `remote-dns` для всего | `local-dns` (77.88.8.8) для РФ-доменов, `remote-dns` (DoH 8.8.8.8 через VPN) для остального | РФ-сайты напрямую без DNS-утечки зарубежных имён |

## Выпуск обновления

1. Поднять `productVersion` в `wails.json` (и `Version` в `main.go`).
2. `./build.sh windows/amd64 -nsis` (нужен `makensis` 3.11+) или `build.ps1` на Windows (нужен NSIS 3.11+) → `build/bin/RedShift-Setup-<версия>.exe`.
3. `powershell -File tools\publish-windows.ps1 -Installer build\bin\RedShift-Setup-<версия>.exe -Version <версия> -Changelog "что нового"` (сервер, ключ и каталог релизов — параметрами `-HostName/-Key/-ReleaseDir` или переменными `REDSHIFT_PUBLISH_*`): заливает установщик, бэкапит `latest.json`, обновляет секцию `windows`, проверяет манифест и sha256 по HTTPS. Установленные клиенты увидят обновление в течение 6 часов.

## Сборка

Нужно: Go ≥ 1.26 (или `GOTOOLCHAIN=auto`), Wails CLI v2.17 (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`), git, make (только Linux/macOS).

```bash
git clone --depth 1 --branch v1.14.4-lx.38 --recurse-submodules --shallow-submodules \
  https://github.com/Leadaxe/sing-box-lx.git third_party/sing-box-lx
./build.sh windows/amd64        # Linux/macOS → build/bin/RedShift.exe (кросс-сборка работает)
```

На Windows: `powershell -File build.ps1`.

Тесты (`SINGBOX_BIN` — путь к собранному `sing-box`, `REAL_VPN_LINK_FILE` — файл с настоящим `vpn://`; без них соответствующие тесты пропускаются):

```bash
go test -tags "$(make -s -C third_party/sing-box-lx -f Makefile.lx lx-print-tags)" -ldflags=-checklinkname=0 ./internal/...
```

## Обновления — формат `latest.json`

Android-поля не трогаем, добавляем секцию:

```json
"windows": {"version": "0.1.3", "url": "https://www.redpillcloud.ru/app/RedShift-Setup-0.1.3.exe", "sha256": "…", "size": 27673430, "changelog": "…"}
```

Клиент сравнивает `version` с собственной, скачивает `url` (только https и только `*.redpillcloud.ru`), сверяет `sha256` (без него не ставит) и запускает установщик с `/S`.

## Данные

`%APPDATA%\RedShift\state.json` — подписки, выбранный сервер, настройки. `last-config.json` — последний конфиг ядра с замаскированными ключами (для диагностики).

## Лицензия

sing-box и sing-box-lx — GPLv3, поэтому RedShift Desktop при распространении тоже GPLv3: исходники нужно публиковать.
