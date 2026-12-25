---
title: Дата-контракты. Protobuf-контракты
description: Правила проектирования и написания protobuf-дата-контрактов (.proto) и работы с ними в Go через protoc/protoc-gen-go/protoc-gen-go-grpc
category: App Development
tags: [data-contracts, protobuf, proto, protoc, protoc-gen-go, protoc-gen-go-grpc, buf]
---

---
**Цель**: Регламентировать проектирование и написание protobuf-дата-контрактов (.proto-файлов) и работу с ними в Go
**Категория правил**: App Development, data contracts, protobuf
**Краткое содержание:** Минимально необходимый набор утилит (protoc, protoc-gen-go, protoc-gen-go-grpc, buf), генерация `.pb.go` обязательной целью Makefile (`go:generate` — опционально), валидация `.proto`), примеры оформления контрактов, правила структуры файла, конвенции имён файлов и сущностей
---

# Дата-контракты. protobuf-контракты

## Введение

protobuf-дата-контракты — это `.proto`-файлы, определяющие сообщения
(`message`), перечисления (`enum`) и сервисные методы (`service`), которыми
сервисы экосистемы обмениваются данными (gRPC, NATS-RPC). `.proto`-файл —
единственный источник истины: Go-код (`.pb.go`) генерируется из него
утилитами и никогда не редактируется вручную.

Связанные документы:
[swagger (json) контракты](../swagger/index.md),
[gRPC-сервер](../../application/grpc/server.md),
[gRPC-клиент](../../application/grpc/client.md).

## Минимально необходимый набор утилит

### Правило 1: protoc — компилятор контрактов

`protoc` — базовый компилятор `.proto`-файлов; без него не работают
плагины генерации Go-кода.

- Установка: `brew install protobuf` (macOS) или пакетный менеджер ОС.
- Проверка установки: `protoc --version` (ожидается `libprotoc 3.x`/`libprotoc 25.x`+).
- Контракты пишутся только на `syntax = "proto3"`; `proto2` запрещён.

### Правило 2: protoc-gen-go — генератор Go-структур сообщений

`protoc-gen-go` — плагин `protoc`, генерирующий `.pb.go` (Go-структуры,
сериализация) из `message`/`enum`.

- Установка: `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest`.
- Обязательный флаг вывода: `--go_out=paths=source_relative:.` —
  генерируемые файлы размещаются рядом с `.proto` с сохранением
  иерархии директорий.

### Правило 3: protoc-gen-go-grpc — генератор Go-кода сервисов

`protoc-gen-go-grpc` — плагин `protoc`, генерирующий `.pb.go` с
интерфейсами клиента/сервера из `service`.

- Установка: `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest`.
- Флаг вывода: `--go-grpc_out=paths=source_relative:.`.

### Правило 4: buf — линтинг и сборка контрактов (рекомендовано)

`buf` — утилита для валидации (`buf lint`), сборки (`buf build`) и
генерации (`buf generate` по `buf.gen.yaml`) контрактов; единообразно
работает с любыми плагинами.

- Установка: `brew install bufbuild/buf/buf` или
  `go install github.com/bufbuild/buf/cmd/buf@latest`.
- Использование опционально: если в репозитории есть `buf.yaml`/`buf.gen.yaml`,
  генерация и линтинг выполняются только через `buf`.
- Пример конфигурации для `buf lint`:
  [buf-example.yaml](../../../examples/data-contracts/buf-example.yaml).

## Работа с утилитами

### Правило 5: Генерация — цель Makefile

Команда генерации `.pb.go` **обязана** быть зафиксирована как цель
Makefile (например, `make proto-generate`): Makefile — единственная
штатная точка входа генерации в репозитории. Директива `go:generate`
допустима как дополнительное удобство рядом с контрактами, но не
заменяет make-цель. Запуск `protoc` вручную допустим только для отладки.

Пример make-таргета (обязательный к наличию в Makefile сервиса,
работающего с контрактами):

```makefile
proto-generate:
	protoc --proto_path=api/proto --go_out=paths=source_relative:api/proto \
	  --go-grpc_out=paths=source_relative:api/proto \
	  api/proto/wallet/v1/*.proto
```

Пример директивы `go:generate` (опционально, как удобство):

```go
//go:generate protoc --proto_path=. --go_out=paths=source_relative:. \
//  --go-grpc_out=paths=source_relative:. wallet/v1/wallet.proto
```

### Правило 6: Валидация контрактов перед коммитом

Перед коммитом изменений `.proto` контракт обязан проходить валидацию:

- `protoc --descriptor_set_out=/dev/null <files>` — проверка компилируемости;
- `buf lint` (при наличии `buf.yaml`) — проверка стилевых правил
  (именование, пакеты, зависимости).

Валидация должна воспроизводиться в CI; локальный прогон — обязанность
автора изменения.

### Правило 7: Сгенерированный код не редактируется вручную

- `.pb.go`-файлы запрещено править руками: любая правка — только в
  `.proto` с последующей перегенерацией.
- Сгенерированные `.pb.go` коммитятся вместе с изменившим их `.proto`
  в одном коммите.
- Устаревшие сгенерированные файлы (от удалённых `.proto`) удаляются
  тем же коммитом.

## Примеры оформления

### Полный пример .proto-файла

```proto
syntax = "proto3";

package crypto_bundle.wallet.v1;

option go_package = "github.com/crypto-bundle/bc-wallet-common-proto/pkg/wallet/v1;walletv1";

// Wallet — кошелёк пользователя.
message Wallet {
  string id = 1;        // уникальный идентификатор
  string user_id = 2;   // владелец кошелька
  string balance = 3;   // баланс в минимальных единицах (десятичная строка)
  WalletStatus status = 4; // текущий статус
}

// WalletStatus — статус кошелька.
enum WalletStatus {
  WALLET_STATUS_PLACEHOLDER = 0; // значение-заглушка, статус не задан
  WALLET_STATUS_ACTIVE = 1;      // активен
  WALLET_STATUS_LOCKED = 2;      // заблокирован
}

// WalletIdentity — идентификаторы кошелька.
message WalletIdentity {
  string id = 1; // уникальный идентификатор кошелька
}

// GetWalletRequest — запрос кошелька.
message GetWalletRequest {
  WalletIdentity identity = 1; // идентификатор кошелька
}

// GetWalletResponse — ответ с данными кошелька.
message GetWalletResponse {
  Wallet wallet = 1; // найденный кошелёк
}

// LockWalletRequest — запрос блокировки кошелька.
message LockWalletRequest {
  WalletIdentity identity = 1; // идентификатор кошелька
}

// LockWalletResponse — ответ после блокировки кошелька.
message LockWalletResponse {
  Wallet wallet = 1; // заблокированный кошелёк
}

// WalletService — управление кошельками пользователей.
service WalletService {
  // GetWallet возвращает кошелёк по идентификатору.
  rpc GetWallet(GetWalletRequest) returns (GetWalletResponse);
  // LockWallet блокирует кошелёк для операций.
  rpc LockWallet(LockWalletRequest) returns (LockWalletResponse);
}
```

### Требования к оформлению

- Каждый `message`, `enum`, `service` и каждый `rpc` имеет комментарий
  на русском языке, начинающийся с имени сущности.
- Каждое поле `message` сопровождается коротким комментарием смысла
  (единицы измерения, формат — для строк и чисел).
- Нулевое значение `enum` — всегда `*_PLACEHOLDER`
  (значение-заглушка; соответствует `enum_zero_value_suffix` в примере
  [buf-example.yaml](../../../examples/data-contracts/buf-example.yaml)).
- Неиспользуемые поля не удаляются, а резервируются через
  `reserved <номера>;` — для обратной совместимости.

## Структура .proto-файла

### Правило 8: Сервисы — в конце файла

Описания `service` размещаются в конце `.proto`-файла. Файл читается
от данных к операциям: сначала структуры, затем — что с ними можно
сделать.

### Правило 9: Структуры данных — до сервисов

Все `message` и `enum`, используемые сервисом, описываются до его
объявления. Порядок внутри группы структур — от базовых сущностей
к зависимым: сначала доменные сущности и их `enum`, затем `Identity`,
затем пары `*Request`/`*Response`.

### Правило 10: Идентификаторы сущности — в структуре Identity

Идентификаторы одной сущности группируются в отдельную структуру
с суффиксом `Identity` (например, `WalletIdentity`) — даже если
идентификатор один. RPC-методы принимают `Identity`-структуры вместо
«голых» строковых полей. Это даёт единую точку расширения контракта:
при появлении составного ключа (например, `id` + `tenant_id`)
изменение локализуется в одной структуре, сигнатуры RPC не меняются.

```proto
// WalletIdentity — идентификаторы кошелька.
message WalletIdentity {
  string id = 1; // уникальный идентификатор кошелька
}
```

## Конвенции имён файлов

- Имя файла — `snake_case`: только нижний регистр, цифры и подчёркивания
  (`wallet_service.proto`); `camelCase` и дефисы запрещены.
- Имя отражает доменную сущность или сервис: `wallet.proto`,
  `wallet_service.proto`. Общие переиспользуемые сообщения — в файлах
  без суффикса `_service` (например, `common.proto`).
- Версии контрактов выделяются директориями: `wallet/v1/wallet_service.proto`;
  мажорные несовместимые изменения — только новой директорией версии (`v2`).
- Один файл — один сервис либо одна связная группа сообщений; «свалки»
  из несвязанных сущностей запрещены.
- Транслитерация имён файлов запрещена — только английские термины домена.

## Конвенции имён сущностей

- `message`, `enum`, `service` — `PascalCase`: `Wallet`, `WalletStatus`,
  `WalletService`.
- Поля `message` — `snake_case`: `user_id`, `created_at`.
- Значения `enum` — `SCREAMING_SNAKE_CASE` с префиксом имени enum:
  `WALLET_STATUS_ACTIVE` (защита от коллизий имён в proto3).
- Аргументы RPC — пары с суффиксами: `GetWalletRequest` /
  `GetWalletResponse`; именование RPC — глагол + сущность в `PascalCase`
  (`GetWallet`, `LockWallet`).
- Имя `package` — точечная нотация `crypto_bundle.<domain>.v<N>`
  (например, `crypto_bundle.wallet.v1`); `option go_package` обязателен
  и совпадает с путём Go-пакета сгенерированного кода.
- Версия в именах сущностей не дублируется: версия задаётся директорией
  и пакетом, а не суффиксами `V1` в именах `message`/`service`.
