# GoDrive

Файловое хранилище на Go, которое можно развернуть на собственном
сервере и управлять файлами с разных устройств через командную строку.

Поддерживается параллельная загрузка и скачивание нескольких файлов.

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

## Использование

### Проверка подключения

```bash
godrive ping
```

### Загрузка файлов

```bash
godrive upload photo.jpg
godrive upload photo.jpg document.pdf video.mp4
godrive upload -d documents/ report.pdf notes.txt
godrive upload -d photos/ *.jpg
```

### Скачивание файлов

```bash
godrive download photo.jpg
godrive download photo.jpg document.pdf video.mp4
godrive download -d ~/Downloads documents/report.pdf
```

Загрузка и скачивание выполняются параллельно, до 4 файлов одновременно.
Флаг `-d` позволяет указать директорию назначения.

### Просмотр содержимого директории

```bash
godrive ls
godrive ls documents/
```

### Создание директории

```bash
godrive mkdir documents
```

### Перемещение и переименование

```bash
godrive mv photo.jpg photos/photo.jpg
godrive mv documents/report.pdf documents/new.pdf
```

### Удаление

```bash
godrive rm photo.jpg
godrive rm documents/report.pdf
```

## Тестирование

Для запуска тестов выполните:

```bash
go test ./...
```
