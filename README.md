# Task Tracker

REST API для задач на Go, Echo и PostgreSQL. Задачи сохраняются между запусками.

## Запуск

Нужны Go 1.26.4 или новее и Docker с Compose.

```bash
docker compose up -d --wait postgres
docker compose run --rm migrations

export DATABASE_URL='postgres://tracker:tracker@127.0.0.1:5433/tracker?sslmode=disable'
go run ./cmd
```

API доступен на `http://127.0.0.1:8080`. Адрес можно изменить через `HTTP_ADDR`. Настройки PostgreSQL в примере предназначены для локального запуска.

Чтобы остановить API, нажмите Ctrl+C. Команда `docker compose down` остановит PostgreSQL и сохранит данные в томе.

## Эндпоинты

| Метод | Путь | Результат |
| --- | --- | --- |
| POST | `/tasks` | `201 Created`, задача и заголовок `Location` |
| GET | `/tasks` | `200 OK`, массив задач по возрастанию ID |
| GET | `/tasks/{id}` | `200 OK`, одна задача |
| PUT | `/tasks/{id}` | `204 No Content`, полная замена редактируемых полей |
| DELETE | `/tasks/{id}` | `204 No Content`, задача удалена |

В JSON для POST и PUT обязательно поле `title`. По умолчанию `description` пустое, `priority` равно 0, а `status` равен `todo`. Допустимые статусы: `todo`, `in_progress`, `done`. Поле `is_completed` вычисляется по статусу `done`. Если запрос некорректен, API возвращает `400 Bad Request`. Если задачи с указанным ID нет, возвращает `404 Not Found`.

## Примеры запросов

Запустите команды в отдельном терминале. В `task` подставьте путь из заголовка `Location`, если API вернул другой ID.

```bash
api=http://127.0.0.1:8080

curl -i --json '{"title":"Проверить API","priority":2}' "$api/tasks"
curl -i "$api/tasks"

task="$api/tasks/1"
curl -i "$task"
curl -i -X PUT --json '{"title":"Проверить API","priority":2,"status":"done"}' "$task"
curl -i "$task"
curl -i -X DELETE "$task"
curl -i "$task"
```

![Создание задачи и получение списка через curl](docs/screenshots/create-and-list.png)

![Чтение, обновление и удаление задачи через curl](docs/screenshots/read-update-delete.png)

## Тесты

```bash
go test ./...
```
