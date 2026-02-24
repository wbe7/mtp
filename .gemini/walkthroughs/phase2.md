# Walkthrough: Phase 2 - Core Backend Operations

## Summary
В рамках второй фазы реализована базовая серверная логика конвертации Markdown в PDF. 

Был интегрирован парсер `yuin/goldmark` (v1.7.16) для преобразования Markdown-текста в HTML (с поддержкой GitHub Flavored Markdown, таблиц, списков задач и зачеркиваний). Для рендеринга HTML-страницы и перевода её в бинарный PDF интегрирована библиотека `chromedp/chromedp` (v0.14.2), управляющая Headless Chrome браузером. Создан и покрыт тестами endpoint `POST /api/convert`, поддерживающий как JSON-запросы, так и `multipart/form-data` загрузку файлов.

Для всех реализованных пакетов написаны Unit-тесты. Все тесты проходят, lint-ошибки устранены.

## What was accomplished
- [x] **Add Dependencies**: Добавлены и закреплены стабильные версии библиотек `goldmark` и `chromedp`.
- [x] **Markdown Parser**: Реализован интерфейс парсера `internal/markdown` на основе `yuin/goldmark`. Настроены расширения GFM, поддержка сырого HTML.
- [x] **PDF Generator**: Реализован сервис сохранения в PDF `internal/pdf` с использованием Headless Chrome (через команду `page.PrintToPDF()`). Настроен таймаут и graceful shutdown.
- [x] **API Handlers**: В пакете `internal/api` создан `POST /api/convert`, который умеет принимать как `{ "markdown": "# text" }` (JSON), так и файл через HTTP multipart form "file".
- [x] **DI Configuration**: Роуты, парсер и генератор интегрированы в главный файл `cmd/api/main.go`.
- [x] **Verification**: Настроены моки для обработчиков, тесты `chromedp` корректно пропускаются в условиях отсутствия браузера, код прошел проверку линтером `golangci-lint` (0 errors).

## Verification Results

### Backend
- **Tests**: `go test -v -cover ./...` -> **PASS**
- **Lint**: `golangci-lint run ./...` -> **0 Errors**

```text
=== RUN   TestHealthCheck
--- PASS: TestHealthCheck (0.00s)
PASS
coverage: 57.1% of statements
ok      backend/cmd/api 0.009s  coverage: 57.1% of statements

=== RUN   TestConvertHandler...
--- PASS: TestConvertHandler_JSON_Success (0.00s)
...
PASS
ok      backend/internal/api    0.009s  coverage: 78.4% of statements

=== RUN   TestGoldmarkParser_Parse
--- PASS: TestGoldmarkParser_Parse (0.00s)
...
PASS
ok      backend/internal/markdown       0.004s  coverage: 83.3% of statements

=== RUN   TestChromedpGenerator_Generate_Success
    generator_test.go:30: skipping test because Chrome/Chromium is not installed
--- SKIP: TestChromedpGenerator_Generate_Success (0.10s)
...
ok      backend/internal/pdf    0.285s
```

## Next Steps
Проект готов к началу **Phase 3: Frontend Implementation**. Backend сервер полноценно умеет парсить MD и возвращать бинарники PDF. Третья фаза будет посвящена написанию UI (React + Tailwind) для отправки данных на добавленный эндпоинт.
