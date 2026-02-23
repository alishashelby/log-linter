# log-linter

Линтер для Go, совместимый с `golangci-lint`, который будет анализирует лог-записи в коде и проверяет их соответствие установленным правилам.

> Поддерживаемые логгеры:
> - `log/slog`
> - `go.uber.org/zap`

## Правила

Линтер проверяет:

1. Сообщение начинается со строчной буквы 
2. Сообщение только на английском языке
3. Сообщение без спецсимволов и эмодзи

    По умолчанию никакие, то есть разрешены только **буквы**, **цифры** и **пробел**. Можно расширить диапазон в конфиге `.golangci.yml`.

4. Сообщение не содержит потенциально чувствительные данные

    По умолчанию ключевые слова: `password`, `token`, `api_key`, `secret`, можно также расширить в конфиге.

## Установка

```bash
git clone https://github.com/alishashelby/log-linter.git
cd log-linter
```

## Интеграция с golangci-lint (Module Plugin System)

1. Конфиг сборки `.custom-gcl.yml`

В корне проекта уже лежит готовый файл `.custom-gcl.yml`. Он подключает этот репозиторий как локальный модульный плагин.

2. Собрать кастомный `golangci-lint` с плагином

В корне репозитория:

```bash
golangci-lint custom -v
```

По умолчанию будет создан бинарник `./custom-gcl`.

3. Конфиг `.golangci.yml`

В корне репозитория уже лежит `.golangci.yml` с включением линтера через:

- `linters.settings.custom.loglint.type: "module"`

#### Настройка правил

Можно отключать/включать правила, переопределять `sensitive keywords` и `allowed_punctuation`:

```yaml
linters:
  settings:
    custom:
      loglint:
        type: "module"
        description: "Checks that log messages' compliance with established rules"
        settings:
          enable_lowercase: true
          enable_english_only: true
          enable_special_symbols: true
          enable_sensitive: true
          sensitive_keywords:
            - password
            - token
            - api_key
            - secret
          allowed_punctuation: ".,_:"
```
> **Примечание**
> 
> `settings: {}` означает “использовать дефолтные настройки” (все проверки включены, keywords/punctuation — по умолчанию).

4. Запуск

Запуск линтинга текущего проекта (или любого другого проекта, если копируешь конфиги/бинарник `custom-gcl`):

```bash
./custom-gcl run --config .golangci.yml ./...
```

Либо не копируя:

```bash
../log-linter/custom-gcl run --config ../log-linter/.golangci.yml ./...
```

### Авто-исправление (SuggestedFixes)

Для части правил существует `SuggestedFixes` (lowercase и спецсимволы) и `golangci-lint` может применить их автоматически:

```bash
../log-linter/custom-gcl run --config ../log-linter/.golangci.yml --fix ./...
```

## Тестирование

### Unit‑тесты правил

Проверяют функции правил напрямую (lowercase/english/special/sensitive), покрытие:

```bash
go test ./pkg/analyzer -coverprofile=coverage.out -coverpkg=./pkg/analyzer/checkers/check_message/rules                    
go tool cover -func=coverage.out
```

### Functional тесты анализатора через `testdata/`

Тестовые файлы для `analysistest` лежат в `testdata/src/rules/*.go`:

```bash
go test ./pkg/analyzer -run TestAll
```

Запуск всех тестов: 
```bash
go test -v ./...
```

> **Примечание**
>
> Также с CI есть джоба с тестированием.

## Примеры использования

1. 0 ошибок

![](images/image_1.png)
2. log/slog

![](images/image_2.png)
3. go.uber.org/zap

![](images/image_3.png)

![](images/image_4.png)

4. Изменение конфигурации - отключение проверки на lowercase

![](images/image_5.png)
5. Изменение конфигурации - убрали ключевое слово password - теперь оно не указывает на потенциально чувствительные данные

![](images/image_6.png)
6. Изменение конфигурации - убрали точку из разрешенных специальных символов

![](images/image_7.png)

7. Авто-исправление

![](images/image_8.png)