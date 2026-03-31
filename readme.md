# Tasks REST API

Простой REST API для управления задачами на Go (`net/http`) с in-memory хранилищем.

## Требования

- Go 1.25+

## Запуск

```bash
go run ./cmd/server
```

Сервер стартует на `http://localhost:8080`.

## Эндпоинты

| Метод | Путь | Описание | Успех |
|---|---|---|---|
| `GET` | `/health` | Проверка доступности сервиса | `200 OK` |
| `GET` | `/tasks` | Получить список задач | `200 OK` |
| `POST` | `/tasks` | Создать задачу | `201 Created` |
| `GET` | `/tasks/{id}` | Получить задачу по ID | `200 OK` |
| `PUT` | `/tasks/{id}` | Обновить задачу по ID | `200 OK` |
| `DELETE` | `/tasks/{id}` | Удалить задачу по ID | `200 OK` |

## OpenAPI

OpenAPI-спецификация находится в файле `openapi.yaml`.

## Потокобезопасность

In-memory хранилище в `internal/storage/storage.go` защищено `sync.RWMutex`, поэтому безопасно при параллельном доступе из нескольких HTTP-обработчиков.

## Формат данных

### Task

```json
{
  "id": 1,
  "title": "Buy milk",
  "done": false,
  "created_at": "optional"
}
```

### Формат ошибок (единый)

```json
{
  "error": {
    "code": "validation_error",
    "message": "title is required"
  }
}
```

## Примеры запросов и ответов

### 1) `GET /health`

Запрос:

```bash
curl -i http://localhost:8080/health
```

Ответ:

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"status":"ok"}
```

### 2) `GET /tasks`

Запрос:

```bash
curl -i http://localhost:8080/tasks
```

Ответ:

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

[]
```

### 3) `POST /tasks` (успех)

Запрос:

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk","done":false}'
```

Ответ:

```http
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8
Location: /tasks/1

{"id":1,"title":"Buy milk","done":false}
```

### 4) `POST /tasks` (ошибка валидации)

Запрос:

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{}'
```

Ответ:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8

{"error":{"code":"validation_error","message":"title is required"}}
```

### 5) `GET /tasks/{id}` (успех)

Запрос:

```bash
curl -i http://localhost:8080/tasks/1
```

Ответ:

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"id":1,"title":"Buy milk","done":false}
```

### 6) `GET /tasks/{id}` (не найдено)

Запрос:

```bash
curl -i http://localhost:8080/tasks/999
```

Ответ:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8

{"error":{"code":"task_not_found","message":"task not found"}}
```

### 7) `PUT /tasks/{id}` (успех)

Запрос:

```bash
curl -i -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy milk and bread","done":true}'
```

Ответ:

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"id":1,"title":"Buy milk and bread","done":true}
```

### 8) `PUT /tasks/{id}` (не найдено)

Запрос:

```bash
curl -i -X PUT http://localhost:8080/tasks/999 \
  -H "Content-Type: application/json" \
  -d '{"title":"Ghost","done":false}'
```

Ответ:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8

{"error":{"code":"task_not_found","message":"task not found"}}
```

### 9) `DELETE /tasks/{id}` (успех)

Запрос:

```bash
curl -i -X DELETE http://localhost:8080/tasks/1
```

Ответ:

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"status":"deleted"}
```

### 10) `DELETE /tasks/{id}` (не найдено)

Запрос:

```bash
curl -i -X DELETE http://localhost:8080/tasks/999
```

Ответ:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8

{"error":{"code":"task_not_found","message":"task not found"}}
```

### 11) Неподдерживаемый метод

Запрос:

```bash
curl -i -X DELETE http://localhost:8080/tasks
```

Ответ:

```http
HTTP/1.1 405 Method Not Allowed
Allow: GET, POST
Content-Type: application/json; charset=utf-8

{"error":{"code":"method_not_allowed","message":"method not allowed"}}
```
