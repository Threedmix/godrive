# GoDrive

GoDrive — файловое хранилище на Go, которое можно развернуть на собственном сервере и удалённо управлять файлами с других устройств через командную строку.

Проект реализован на стандартной библиотеке Go без сторонних зависимостей. Взаимодействие клиента и сервера осуществляется по HTTP, без TLS и авторизации.

## Установка сервера

Для сборки необходимы Git и Go 1.26.5 или новее.

```bash
git clone https://github.com/Threedmix/godrive.git
cd godrive

go build -o godrive-server ./cmd/godrive-server
sudo install -m 755 godrive-server /usr/local/bin/
```

Создайте файл `server.json`:

```json
{
  "listen_addr": "0.0.0.0",
  "port": 8080,
  "data_dir": "./data"
}
```

Запустите сервер:

```bash
godrive-server --config server.json
```

Директория хранения создаётся автоматически. По умолчанию используется порт 8080, который при необходимости можно изменить в конфигурации. Для удалённого подключения выбранный порт должен быть доступен.

## Установка клиента

На клиентском устройстве выполните:

```bash
git clone https://github.com/Threedmix/godrive.git
cd godrive

go build -o godrive ./cmd/godrive
sudo install -m 755 godrive /usr/local/bin/
```

Укажите IP-адрес сервера и проверьте подключение:

```bash
godrive config set server http://SERVER_IP:8080
godrive ping
```

Конфигурация клиента создаётся и сохраняется автоматически.

## Команды

| Команда | Описание |
|---|---|
| `godrive ping` | Проверка подключения |
| `godrive upload photo.jpg` | Загрузка файла |
| `godrive upload photo.jpg photos/photo.jpg` | Загрузка по указанному пути |
| `godrive download photos/photo.jpg` | Скачивание файла |
| `godrive ls` | Просмотр хранилища |
| `godrive ls photos/` | Просмотр директории |
| `godrive mkdir photos` | Создание директории |
| `godrive mv old.txt new.txt` | Перемещение и переименование |
| `godrive rm photo.jpg` | Удаление файла или пустой директории |
| `godrive config show` | Просмотр конфигурации |

## Тестирование

Для запуска тестов выполните:

```bash
go test ./...
```
