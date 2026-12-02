# Разработка и интеграция микросервиса на Go

Микросервис на языке Go (1.26) для управления пользователями с асинхронным аудитом в S3-совместимое хранилище, ограничением скорости запросов (Rate Limiting) и экспортом метрик для Prometheus.

## Архитектура
* GO 1.26-alpine
* Используемые библиотеки:
    * gorilla/mux – HTTP-роутинг.
    * minio-go – клиент для S3-совместимого хранилища.
    * golang.org/x/time/rate – rate limiting.
    * prometheus/client_golang – сбор метрик.
* Silo
* Prometheus

## Запуск проекта

1. Создание файла .env в корне проекта

```env
S3_ENDPOINT=silo:9000
S3_ACCESS_KEY=minioadmin
S3_SECRET_KEY=minioadmin
S3_BUCKET=audit-logs
S3_USE_SSL=false

SMTP_HOST=
SMTP_PORT=
SMTP_EMAIL=
SMTP_PASSWORD=

```

RATE_LIMIT, RATE_BURST могут быть заданы в docker-compose.yml.

```
    environment:
      RATE_LIMIT: ${RATE_LIMIT:-1000}
      RATE_BURST: ${RATE_BURST:-100}
```

2. Запуск сервисов через Docker Compose

```bash
docker compose up -d --build
```


## REST API

Реализованы запросы:
* GET /api/users – получение списка всех пользователей.
* GET /api/users/{id} – получение конкретного пользователя.
* POST /api/users – создание нового пользователя.
* PUT /api/users/{id} – обновление данных пользователя.
* DELETE /api/users/{id} – удаление пользователя.
* GET /api/audit – получение списка логов для проверки интеграции с S3.
* GET /metrics – получение метрик приложения для Prometheus (`http_requests_total`, `http_request_duration_seconds`).


## Примеры запросов (curl)

### 1. Создание пользователя (POST)
```bash
curl -i -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Anna", "email": "akulackovan@gmail.com"}'
```

### 2. Получение списка пользователей (GET)
```bash
curl -i http://localhost:8080/api/users
```

### 3. Получение пользователя по ID (GET)
```bash
curl -i http://localhost:8080/api/users/1
```

### 4. Обновление пользователя (PUT)
```bash
curl -i -X PUT http://localhost:8080/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Anna Updated", "email": "anna.new@example.com"}'
```

### 5. Удаление пользователя (DELETE)
```bash
curl -i -X DELETE http://localhost:8080/api/users/1
```

### 6. Получение логов (GET)
```bash
curl -i http://localhost:8080/api/audit
```

### 7. Получение метрик Prometheus (GET)
```bash
curl -i http://localhost:8080/metrics
```


## Структура проекта

```
│   .env
│   docker-compose.yml
│   Dockerfile
│   go.mod
│   go.sum
│   main.go
│   prometheus.yml
│   README.md
│   
├───handlers
│       integration_handler.go
│       user_handler.go
│       
├───metrics
│       prometheus.go
│       
├───models
│       audit.go
│       user.go
│       
├───services
│       integration_service.go
│       user_service.go
│       
└───utils
        logger.go
        rate_limiter.go

```


## Нагрузочное тестирование

Было выполнено нагрузочное тестировие со следующими параметрами:

| № | RATE_LIMIT | RATE_BURST | Используемая команда |
|:---|:---|:---|:---|
| 1 | 1000000 | 100 | wrk -t2 -c20 -d30s http://localhost:8080/api/users |
| 2 | 1000 | 100 | wrk -t2 -c20 -d10s http://localhost:8080/api/users |

### Первый прогон

В результате прогона были получены следующие результаты:
* Requests/sec > 1000, составляет 15498.81.
* Latency Avg < 10 мс; 2.06ms.
* Отсутсвуют строки Socket errors и Non-2xx.

```
Running 30s test @ http://localhost:8080/api/users
  2 threads and 20 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency     2.06ms    3.02ms  52.03ms   90.72%
    Req/Sec     7.79k     1.26k   11.08k    68.33%
  465408 requests in 30.03s, 48.82MB read
Requests/sec:  15498.81
Transfer/sec:      1.63MB
```


### Второй прогон

Значение RATE_LIMIT было изменено на 1000 в файле .env, приложение было перезапущено.

В результате прогона были получены следующие результаты:
* Наличие строки Non-2xx.

```
Running 10s test @ http://localhost:8080/api/users
  2 threads and 20 connections
  Thread Stats   Avg      Stdev     Max   +/- Stdev
    Latency     2.07ms    3.00ms  36.93ms   90.36%
    Req/Sec     8.01k     1.31k   11.15k    65.50%
  159416 requests in 10.00s, 27.12MB read
  Non-2xx or 3xx responses: 149318
Requests/sec:  15936.59
Transfer/sec:      2.71MB
```

При просмотре метрик зафиксировано наличие записи со статусом "429".

```
vagrant@ubuntu-jammy:app$ curl localhost:8080/metrics | grep "http_requests_total"
  % Total    % Received % Xferd  Average Speed   Time    Time     Time  Current
                                 Dload  Upload   Total   Spent    Left  Speed
100 11590    0 11590    0     0  1137k      0 --:--:-- --:--:-- --:--:-- 1257k
# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{endpoint="/api/users",method="GET",status="200"} 10101
http_requests_total{endpoint="/api/users",method="GET",status="429"} 149333
http_requests_total{endpoint="/metrics",method="GET",status="200"} 44
http_requests_total{endpoint="/metrics",method="GET",status="429"} 1
```

