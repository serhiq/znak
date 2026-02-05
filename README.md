# poc-znak

MVP сервис для проверки срока годности товаров по коду маркировки Честного Знака.

## Возможности

- **Проксирование запросов** — получение raw JSON от `mobile.api.crpt.ru`
- **Проверка срока годности** — расчёт оставшихся дней для воды (и других категорий в будущем)
- **Обработка спецсимволов** — корректная работа с GS-разделителем (`\u001d`), `&`, пробелами

## Стек

- Go 1.25+
- [Fiber](https://github.com/gofiber/fiber) — HTTP фреймворк
- [resty](https://github.com/go-resty/resty) — HTTP клиент
- [zap](https://github.com/uber-go/zap) — логирование
- [fx](https://github.com/uber-go/fx) — dependency injection

## Установка

```bash
git clone https://github.com/username/poc-znak.git
cd poc-znak
go mod tidy
```

## Запуск

```bash
# Обычный запуск
go run .

# Или через make
make run

# С hot-reload (требуется air)
make dev
```

Сервис стартует на `http://127.0.0.1:3000`

## Endpoints

### `POST /api/v1/marking/check`

Проксирует запрос к `mobile.api.crpt.ru/mobile/check`.

**Request:**
```json
{
  "code": "\\u001D0104607031101148215Mbl3,J&cdBSb\\u001D93GL0l"
}
```

**Response:** Raw JSON от upstream (bytes в bytes)

### `POST /api/v1/marking/expired`

Проверяет срок годности (поддерживаются: вода, молоко).

**Request:**
```json
{
  "code": "\\u001D0104607031101148215Mbl3,J&cdBSb\\u001D93GL0l"
}
```

**Response 200 (срок найден):**
```json
{
  "ok": true,
  "expired": false,
  "expire_ms": 1786147200000,
  "check_ms": 1770274796249,
  "seconds_left": 15872403,
  "has_expiration": true
}
```

**Поля ответа:**

| Поле | Источник | Тип | Описание | Пример |
|------|----------|-----|----------|--------|
| `ok` | 🖥️ Сервер | `bool` | Успешность обработки запроса (не путать с `expired`!) | `true` — запрос обработан, данные о сроке получены |
| `expired` | 🖥️ Сервер | `bool` | Просрочен ли товар на момент проверки | `false` — товар ещё годен |
| `expire_ms` | 📡 ЧЗ | `int64` | Unix timestamp окончания срока годности (UTC, мс). Поле `waterData.expireDate` | `1786147200000` = 8 авг 2026 00:00:00 UTC |
| `check_ms` | 📡 ЧЗ | `int64` | Unix timestamp момента проверки (UTC, мс). Поле `checkDate` из ответа ЧЗ | `1770274796249` — время, когда ЧЗ проверил код |
| `seconds_left` | 🖥️ Сервер | `int64` | Сколько секунд осталось до просрочки. Вычисляется: `(expire_ms - check_ms) / 1000` | `15872403` ≈ 183 дня |
| `has_expiration` | 🖥️ Сервер | `bool` | Есть ли у товара данные о сроке годности. `true` если `category == "water"` и `expireDate > 0` | `true` — срок найден и валиден |

**Легенда:** 📡 ЧЗ — поле из ответа `mobile.api.crpt.ru`, 🖥️ Сервер — вычисляется нами

**Примечания:**
- `check_ms` берётся из поля `checkDate` ответа ЧЗ, а не от текущего времени сервера
- `seconds_left` не бывает меньше 0 (если срок истёк, будет 0)
- `expire_ms` — начало даты просрочки в UTC; товар считается просроченным **строго в этот момент**

**Response 200 (срок не найден / не вода):**
```json
{
  "ok": true,
  "has_expiration": false
}
```

**Ошибки:**
- `400 INVALID_CODE` — пустой или отсутствующий код
- `502 UPSTREAM_ERROR` — ошибка upstream
- `504 UPSTREAM_TIMEOUT` — таймаут upstream

## Тестирование

```bash
# Запуск тестов
make test

# Линтинг
make lint

# Сборка
make build
```

## Структура проекта

```
.
├── internal/
│   ├── app.go                 # Точка входа приложения
│   ├── config/                # Конфигурация
│   ├── server/
│   │   ├── module.go          # DI wiring
│   │   └── handlers/
│   │       ├── core/          # Общий код (upstream client)
│   │       ├── check/         # Проксирование запросов
│   │       └── expire/        # Проверка срока годности
│   └── ...
├── request.http               # Примеры успешных запросов
├── request-test.http          # Тестовые сценарии
├── Makefile
└── go.mod
```

## Особенности реализации

### Расчёт срока годности

- `expireDate` из API ЧЗ — Unix timestamp в мс (UTC)
- Срок считается истекшим **строго в момент** `expireDate`
- Расчёт ведётся относительно `checkDate` из ответа ЧЗ (не от текущего времени сервера)

См. [expire.md](internal/server/handlers/expire/expire.md) для подробностей о семантике дат.

