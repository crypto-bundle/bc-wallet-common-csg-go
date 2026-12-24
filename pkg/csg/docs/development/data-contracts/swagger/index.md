---
title: Дата-контракты. Swagger (json) контракты
description: Правила проектирования и написания swagger/OpenAPI-дата-контрактов (json) HTTP-сервисов и работы с утилитами swaggo/swag и валидаторами спецификаций
category: App Development
tags: [data-contracts, swagger, openapi, json, swag, swaggo, redocly]
---

---
**Цель**: Регламентировать проектирование и написание swagger (json) дата-контрактов HTTP-сервисов и работу с утилитами их генерации и валидации
**Категория правил**: App Development, data contracts, swagger/OpenAPI
**Краткое содержание:** Минимально необходимый набор утилит (swaggo/swag CLI, Redocly CLI), генерация `docs.go`/`swagger.json`/`swagger.yaml` через `go:generate`/make-таргеты, валидация спецификаций, примеры оформления контрактов, конвенции имён файлов и сущностей
---

# Дата-контракты. Swagger (json) контракты

## Введение

Swagger (OpenAPI) дата-контракты — это спецификации HTTP API
(`swagger.json`/`swagger.yaml`), описывающие endpoints, операции, параметры
и схемы запросов/ответов. В экосистеме исходником контракта служат
аннотации swaggo в Go-коде хэндлеров; `docs.go`, `swagger.json` и
`swagger.yaml` генерируются из них утилитами и не редактируются вручную.

Связанные документы:
[protobuf контракты](../protobuf/index.md),
[HTTP-хэндлеры](../../application/http/handlers.md),
[HTTP-сервер](../../application/http/server.md).

## Минимально необходимый набор утилит

### Правило 1: swag — генератор swagger-спецификации из аннотаций

`swag` (swaggo/swag) — CLI-утилита, сканирующая аннотации Go-кода и
генерирующая `docs.go`, `swagger.json`, `swagger.yaml` в директории `docs/`.

- Установка: `go install github.com/swaggo/swag/cmd/swag@latest`.
- Проверка установки: `swag --version`.
- Генерируемые файлы обязаны воспроизводиться командой из репозитория
  (см. Правило 3), а не создаваться вручную.

### Правило 2: Redocly CLI — валидация и линтинг спецификаций

Redocly CLI (`redocly`) — валидатор и линтер OpenAPI-спецификаций
(`redocly lint swagger.yaml`, `redocly build-docs swagger.yaml` для
просмотра).

- Установка: `npm install -g @redocly/cli` (требуется Node.js 18+)
  либо `brew install redocly`.
- Проверка установки: `redocly --version`.
- Альтернатива (допустимая): `@apidevtools/swagger-cli`
  (`swagger-cli validate swagger.yaml`) — если она уже принята
  в репозитории, добавлять Redocly не обязательно.

## Работа с утилитами

### Правило 3: Генерация — только через swag init по go:generate или make-таргету

Команда генерации фиксируется в репозитории: директива `go:generate`
(обычно в `doc.go` рядом с `main`) либо make-таргет (например,
`make swagger-generate`). Запуск вручную допустим только для отладки.

Пример директивы:

```go
//go:generate swag init -g cmd/service/main.go -o docs --parseDependency
```

Пример make-таргета:

```makefile
swagger-generate:
	swag init -g cmd/service/main.go -o docs --parseDependency
```

Флаг `--parseDependency` обязателен, если схемы запросов/ответов
импортируются из внешних пакетов.

### Правило 4: Валидация спецификации перед коммитом

Перед коммитом изменений, затрагивающих аннотации или спецификацию,
обязан выполняться прогон:

- `redocly lint docs/swagger.yaml` (или `swagger-cli validate docs/swagger.yaml`);
- при наличии правил уровня ошибок — правки до чистого прогона.

Валидация должна воспроизводиться в CI; локальный прогон — обязанность
автора изменения.

### Правило 5: Сгенерированный код не редактируется вручную

- `docs.go`, `swagger.json`, `swagger.yaml` запрещено править руками:
  любая правка — только в аннотациях Go-кода (или в исходной
  спецификации, если контракт ведётся отдельным файлом) с последующей
  перегенерацией.
- Сгенерированные файлы коммитятся вместе с изменившими их аннотациями
  в одном коммите.
- Ручная правка только одного из трёх файлов (`docs.go` без
  `swagger.json`/`swagger.yaml` и наоборот) запрещена — три файла всегда
  обновляются вместе.

## Примеры оформления

### Аннотации хэндлера (источник контракта)

```go
// GetWallet godoc
// @Summary      Возвращает кошелёк по идентификатору
// @Description  Возвращает данные кошелька пользователя
// @Tags         Wallet
// @Produce      json
// @Param        id   path      string  true  "Идентификатор кошелька"
// @Success      200  {object}  v1.GetWalletResponse
// @Failure      404  {object}  v1.ErrorResponse
// @Failure      500  {object}  v1.ErrorResponse
// @Router       /v1/wallets/{id} [get]
func (h *Handler) GetWallet(w http.ResponseWriter, r *http.Request) {
    // ...
}
```

### Фрагмент сгенерированной спецификации

```yaml
paths:
  /v1/wallets/{id}:
    get:
      tags:
        - Wallet
      summary: Возвращает кошелёк по идентификатору
      operationId: getWallet
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
      responses:
        '200':
          description: OK
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/v1.GetWalletResponse'
        '404':
          description: Кошелёк не найден
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/v1.ErrorResponse'
components:
  schemas:
    v1.GetWalletResponse:
      type: object
      properties:
        wallet:
          $ref: '#/components/schemas/v1.Wallet'
```

### Требования к оформлению

- Каждый хэндлер сопровождается полным блоком аннотаций: `@Summary`,
  `@Description`, `@Tags`, `@Produce`, `@Param`, `@Success`, `@Failure`,
  `@Router`; `@Accept` добавляется для хэндлеров, принимающих тело запроса.
- Документированы все коды ответов, которые возвращает хэндлер
  (успех + все варианты ошибок).
- Схемы запросов/ответов — именованные Go-структуры (DTO), а не анонимные
  объекты в аннотациях.
- `@Description` и тексты `summary`/`description` в спецификации —
  на русском языке.

## Конвенции имён файлов

- Генерируемые файлы размещаются в директории `docs/` корня сервиса и
  именуются фиксированно: `docs.go`, `swagger.json`, `swagger.yaml`.
- Имена генерируемых файлов не изменяются и не дополняются суффиксами
  версий: версионирование выполняется префиксом пути (`/v1/...`), а не
  именами файлов.
- Если контракт ведётся отдельной спецификацией (без аннотаций),
  файл спецификации — `snake_case` с суффиксом версии формата:
  `wallet_api.v1.yaml` — и размещается рядом с кодом сервиса, а не
  в произвольных директориях.
- Транслитерация имён файлов запрещена — только английские термины домена.

## Конвенции имён сущностей

- Пути endpoints — `kebab-case` с префиксом версии: `/v1/wallet-locks`.
- Теги (`@Tags`) — имя доменной сущности в единственном числе,
  `PascalCase`: `Wallet`, `Transaction`.
- `operationId` — глагол + сущность в `lowerCamelCase`: `getWallet`,
  `lockWallet`.
- Именованные схемы (DTO) — `PascalCase` с суффиксами роли:
  `GetWalletRequest`, `GetWalletResponse`, `ErrorResponse`;
  именование структур — в коде Go, схемы в спецификации наследуют
  эти имена.
- Поля схем (JSON) — `camelCase`: `userId`, `createdAt` — как
  принято в JSON-экосистеме; именование задаётся json-тегами Go-структур.
- Коды ответов — семантически корректные: `200`/`201` — успех, `400` —
  невалидный запрос, `401` — неаутентифицирован, `403` — запрещено,
  `404` — не найдено, `409` — конфликт состояния, `500` — внутренняя
  ошибка; нестандартные коды не вводятся.
