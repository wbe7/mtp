# Architecture: Markdown to PDF

## Overview & Goals
Создание минималистичного веб-приложения для конвертации Markdown в PDF, являющегося упрощенной версией markdowntopdf.com (без авторизации и биллинга). Основная цель — быстрая и надежная конвертация с сохранением стилей (GitHub Flavored Markdown).

## System Design
```mermaid
graph TD
    Client[Web Browser\nReact/Tailwind] -->|Markdown/File| API[Go/Gin Backend]
    API -->|Parse MD to HTML| Renderer[goldmark]
    API -->|Convert HTML to PDF| PDFGen[Headless Chrome / chromedp]
    PDFGen -->|PDF Blob| API
    API -->|Download Response| Client
```

## Tech Stack
Согласно глобальным правилам пользователя:
- **Frontend (Web Simple)**: 
  - TypeScript (Strict)
  - JavaScript Runtime / Env: Bun
  - Build Tool: Vite 7.3+
  - UI: React 19, Tailwind CSS, Zustand
  - Linter: Biome
- **Backend (API)**:
  - Language: Go
  - Framework: Gin, Zap (logger)
  - Configuration: `cleanenv`
  - Linter: golangci-lint
  - PDF Generation: `chromedp` (в пуле воркеров для ограничения ресурсов)
  - MD Parsing: `yuin/goldmark`
  - HTML Sanitization: `microcosm-cc/bluemonday`

## System Operations & Security (Production Readiness)
- **Graceful Shutdown**: Бэкенд должен корректно завершать работу, очищая контексты Хрома и предотвращая появление процессов-зомби.
- **Resource Limits**: 
  - Semaphore/Worker Pool для контроля concurrency рендеринга PDF.
  - Жёсткие таймауты (`context.WithTimeout`) на все операции с `chromedp`.
  - Ограничение размера Request Body (например, 5MB).
- **Security**:
  - Строгая HTML санитизация входящего Markdown после конвертации.
  - Безопасные флаги для запуска `chromedp` (отключение локального доступа, изоляция процесса).
  - CORS Middleware для взаимодействия с фронтендом.
- **Observability & Deployment**: 
  - Наличие `/api/health` для Health-чеков.
  - Поставка в виде Docker контейнера.

## Project Layout
```text
/
├── .gemini/               # ИИ документация и правила
│   ├── docs/
│   └── walkthroughs/
├── backend/               # Go Backend API
│   ├── cmd/               # Entrypoints
│   ├── internal/          # Business logic
│   └── pkg/               # Helpers
└── frontend/              # Bun + Vite React App
    ├── src/
    │   ├── components/
    │   ├── store/
    │   └── utils/
    ├── index.html
    └── package.json
```

## Data Models
Состояние не сохраняется в БД (transient).
- **Request**: Передача структуры с Markdown текстом или загрузка `.md` файла.
- **Response**: Бинарный поток `application/pdf`.
