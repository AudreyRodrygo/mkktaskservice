# Task Service

REST API для управления задачами в командах: роли, история изменений, комментарии, отчеты.

Стек: **Go, MySQL 8, Redis, Docker Compose**.

## Быстрый старт

```bash
cp .env.example .env      # заполнить пароли и JWT_SECRET
docker compose up -d --build
```

Поднимутся MySQL, Redis, прогонятся миграции и стартует API на `http://localhost:8090`.

Проверка: `curl http://localhost:8090/health` → `ok`.

Локальный запуск без Docker (нужны запущенные mysql и redis из compose):

```bash
make up                                   # только mysql + redis
make migrate-up                           # миграции (нужен CLI golang-migrate)
JWT_SECRET=dev-secret make run
```

## Архитектура

Слоистая: `handler → service → repository → MySQL/Redis`.

- `internal/domain` — сущности и доменные ошибки, ни от чего не зависит
- `internal/repository` — SQL и Redis, ничего не знает о бизнес-правилах
- `internal/service` — бизнес-логика и проверки прав; зависит от интерфейсов, а не от БД
- `internal/handler` — HTTP: DTO, валидация, маппинг доменных ошибок в статусы
- `internal/middleware` — auth (JWT), rate limit, метрики
- `pkg/` — jwt, httpx, email (мок + circuit breaker)

Роли в команде: `owner` > `admin` > `member`. Роль не кладется в JWT — она
своя в каждой команде и проверяется по базе на каждый запрос.

## API

Все ручки, кроме register/login, требуют `Authorization: Bearer <token>`.

```bash
# регистрация и вход
curl -X POST localhost:8090/api/v1/register -H 'Content-Type: application/json' \
  -d '{"email":"liza@example.com","password":"supersecret1","name":"Liza"}'

curl -X POST localhost:8090/api/v1/login -H 'Content-Type: application/json' \
  -d '{"email":"liza@example.com","password":"supersecret1"}'
# → {"token":"..."}

TOKEN=...

# команды
curl -X POST localhost:8090/api/v1/teams -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"name":"backend"}'
curl localhost:8090/api/v1/teams -H "Authorization: Bearer $TOKEN"
curl -X POST localhost:8090/api/v1/teams/1/invite -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"email":"user2@example.com","role":"member"}'

# задачи
curl -X POST localhost:8090/api/v1/tasks -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"team_id":1,"title":"Настроить CI","priority":"high"}'
curl "localhost:8090/api/v1/tasks?team_id=1&status=todo&page=1&page_size=20" \
  -H "Authorization: Bearer $TOKEN"
curl -X PUT localhost:8090/api/v1/tasks/1 -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"status":"done"}'
curl localhost:8090/api/v1/tasks/1/history -H "Authorization: Bearer $TOKEN"

# комментарии
curl -X POST localhost:8090/api/v1/tasks/1/comments -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"content":"готово, смотрите"}'
curl localhost:8090/api/v1/tasks/1/comments -H "Authorization: Bearer $TOKEN"

# отчеты (сложные SQL)
curl localhost:8090/api/v1/stats/team-summary -H "Authorization: Bearer $TOKEN"
curl localhost:8090/api/v1/stats/top-creators -H "Authorization: Bearer $TOKEN"
curl localhost:8090/api/v1/stats/invalid-assignees -H "Authorization: Bearer $TOKEN"
```

Правила прав:

- создать задачу может только член команды; исполнитель обязан быть членом команды
- обновлять чужую задачу может owner/admin, member — только свою (автор или исполнитель)
- приглашать может owner/admin; выдать роль admin — только owner
- `assignee_id: 0` в PUT снимает исполнителя

## Сложные SQL (`internal/repository/mysql/stats_repo.go`)

1. **team-summary** — JOIN 3 таблиц + агрегация: название команды, число участников,
   done-задачи за 7 дней. Условие по дате внутри `CASE`, а не в `WHERE`, чтобы LEFT JOIN
   не терял команды без задач; `COUNT(DISTINCT ...)` против задвоения от перемножения JOIN.
2. **top-creators** — CTE + оконная функция `ROW_NUMBER() OVER (PARTITION BY team_id ...)`:
   топ-3 автора задач в каждой команде за месяц.
3. **invalid-assignees** — анти-джойн через `NOT EXISTS`: задачи, где исполнитель
   не является членом команды задачи (валидация целостности).

Все отчеты ограничены командами, в которых состоит вызывающий.

## Оптимизация

- **Redis-кеш** списка задач команды, TTL 5 минут (`CACHE_TASK_LIST_TTL`).
  Инвалидация версионным ключом: `INCR tasks:team:{id}:ver` при любом изменении задач —
  O(1), без `SCAN`/`KEYS`. Старые ключи убирает TTL. При недоступном Redis сервис
  просто ходит в MySQL (кеш — не источник правды).
- **Индексы**: составной `(team_id, status, assignee_id)` под фильтрацию списка,
  `(task_id, changed_at)` под историю, `(created_by, created_at)` и
  `(team_id, status, completed_at)` под отчеты. FK-колонки покрыты индексами.
- **Пул соединений**: `SetMaxOpenConns/SetMaxIdleConns/SetConnMaxLifetime` из конфига.
- **Пагинация на уровне БД**: `LIMIT/OFFSET` + отдельный `COUNT`, `page_size` ограничен 100.

## Надежность и наблюдаемость

- **Circuit breaker** (sony/gobreaker) вокруг мок email-сервиса приглашений:
  3 подряд ошибки → open на 30 секунд. Сбой почты не откатывает приглашение.
- **Rate limiting**: token bucket 100 req/min на пользователя (по user id из JWT),
  на публичных register/login — жестче, 20 req/min по IP. Ответ 429 + `Retry-After`.
- **Graceful shutdown**: по SIGINT/SIGTERM сервер перестает принимать новые запросы
  и до 10 секунд дорабатывает текущие, затем закрываются пулы БД и Redis.
- **Prometheus** на `/metrics`: `http_requests_total{method,path,status}` и
  `http_request_duration_seconds`. В метках — шаблон роута (`/api/v1/tasks/{id}`),
  а не URL, чтобы не взрывать кардинальность. В проде `/metrics` стоит выносить
  на внутренний порт — здесь оставлен на общем для простоты проверки.
- **Конфигурация** через ENV с дефолтами (`internal/config`), fail-fast валидация
  на старте (пустой `JWT_SECRET` — сервис не стартует).

## Тесты

```bash
make test               # юниты (бизнес-логика на фейках, без внешних зависимостей)
make test-integration   # + testcontainers: реальные MySQL и Redis в Docker
make cover              # покрытие с интеграционными
```

- Юниты покрывают критическую бизнес-логику: RBAC (включая ветки запретов),
  защиту от перебора email на логине, запись истории, `completed_at` при переходе в done.
  Покрытие сервисного слоя ~90%.
- Интеграционные тесты гоняют репозитории и все 3 отчетных SQL на настоящем MySQL
  (те же миграции, что и в проде), кеш — на настоящем Redis.

## Схема данных

6 таблиц: `users`, `teams`, `team_members` (m2m + роль), `tasks`,
`task_history` (аудит, строка на каждое измененное поле), `task_comments`.
10 внешних ключей, политики удаления по смыслу: членства и история удаляются
с командой/задачей (CASCADE), автор задачи защищен (RESTRICT), исполнитель
при удалении обнуляется (SET NULL).
