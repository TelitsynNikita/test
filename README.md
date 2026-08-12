# SSH Script Manager

Тестовое задание: Go-сервис удалённо подключается к Linux-хостам по SSH, создаёт bash-скрипты из шаблонов, разворачивает агент мониторинга и принимает callback-события.

## Архитектура

Сервис запускает два HTTP API:

- `:8080` — `POST /create`
- `:8081` — `POST /callback`

На удалённый Linux-хост по SSH загружаются:

- Go-agent;
- конфигурация агента;
- сгенерированный bash-скрипт.

Агент использует Linux audit subsystem (`auditctl`/`ausearch`) для наблюдения за файлами в каталоге скриптов. События отправляются на callback API.

## Почему audit, а не wrapper/inotify

`inotify` удобен для файловых изменений, но не является надёжным источником системного события `execve`. Wrapper также меняет исполняемый файл и не покрывает все варианты его запуска.

Поэтому агент устанавливает audit watch на каталог скриптов и анализирует audit events.

## Требования к target Linux host

Для агента нужны:

- Linux;
- root privileges;
- `auditctl`;
- `ausearch`;
- запущенная audit subsystem.

Точный способ установки auditd зависит от дистрибутива и намеренно не зашит в сервис: автоматический `apt-get` на произвольном Linux-хосте был бы плохой практикой.

## Запуск

```bash
cp .env.example .env
make build
make build-agent
./bin/server
```

Для Docker:

```bash
export CALLBACK_URL=http://<IP-адрес-сервера>:8081/callback
export CALLBACK_TOKEN=some-secret
docker compose up --build
```

`CALLBACK_URL` должен быть адресом, доступным с удалённого Linux-хоста. `localhost` здесь использовать нельзя.

## Создание скрипта

```bash
curl -X POST http://localhost:8080/create \
  -H 'Content-Type: application/json' \
  -d '{
    "host": "192.168.1.10",
    "user": "root",
    "password": "password",
    "template": "template1"
  }'
```

Ответ:

```json
{
  "script_id": "uuid",
  "script_path": "/opt/script-monitor/scripts/uuid.sh",
  "created_at": "2026-08-13T00:00:00Z"
}
```

## Callback

Агент отправляет:

```json
{
  "user": "root",
  "script": "/opt/script-monitor/scripts/uuid.sh",
  "action": "execute",
  "time": "2026-08-13T00:00:00Z"
}
```

с заголовком:

```text
Authorization: Bearer <CALLBACK_TOKEN>
```

Сервис связывает событие со скриптом по `script` path и сохраняет его в PostgreSQL.

## Безопасность

- SSH credentials не сохраняются в PostgreSQL.
- Callback защищён bearer token.
- Пути скриптов генерируются самим сервисом через UUID.
- Пользовательский путь не передаётся в shell-команды без quoting.
- SSH host key verification можно включить через `SSH_STRICT_HOST_KEY_CHECKING=true` и `SSH_KNOWN_HOSTS`.
- В production callback endpoint следует дополнительно ограничивать сетью/TLS.

## Компромиссы

Это тестовое задание, поэтому решение намеренно не превращено в распределённую систему с очередями.

БД и удалённый host не участвуют в общей транзакции. При ошибке записи скрипта в БД выполняется compensating cleanup удалённого файла.

Agent запускается как отдельный процесс через SSH. Для production можно заменить это на systemd unit и сделать идемпотентную установку/обновление агента.

## Тестирование

```bash
make test
make race
```
