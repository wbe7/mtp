# Architecture: Markdown to PDF

## Overview & Goals
Создание минималистичного веб-приложения для конвертации Markdown в PDF, являющегося упрощенной версией markdowntopdf.com. Проект ориентирован на надежность, безопасность и высокую точность отображения (GFM).

## System Design
```mermaid
graph TD
    Client[Web Browser\nReact/Tailwind] -->|Markdown/File| API[Go/Gin Backend]
    API -->|Parse MD to HTML| Renderer[goldmark]
    API -->|Sanitize HTML| Sanitizer[bluemonday]
    API -->|Convert HTML to PDF| PDFGen[Headless Chrome / chromedp]
    PDFGen -->|Apply GFM Styles| AssetInjection[github-markdown.css]
    AssetInjection --> PDFGen
    PDFGen -->|PDF Blob| API
    API -->|Download Response| Client
```

## Tech Stack
- **Frontend**: 
  - TypeScript (Strict)
  - JavaScript Runtime: Bun
  - Build Tool: Vite 7.4+
  - UI: React 19, Tailwind CSS v4, Zustand
  - Linter: Biome
- **Backend**:
  - Language: Go 1.24
  - Framework: Gin, Zap (logger), cleanenv (config)
  - Middleware: CORS (gin-contrib), Custom Zap Logger & Recovery
  - PDF Generation: `chromedp` (Chromium)
  - MD Parsing: `yuin/goldmark`
  - HTML Sanitization: `microcosm-cc/bluemonday`

## System Operations & Security
- **Configuration**: Управление через переменные окружения и `.env` файлы (библиотека `cleanenv`).
- **Resource Management**: 
  - Буферный канал (Semaphore) ограничивает количество одновременных процессов Chromium.
  - Таймауты на уровне контекстов Go для всех тяжелых операций.
- **Security**:
  - Многослойная очистка HTML перед рендерингом.
  - Ограничение размера тела запроса (5MB).
  - Безопасные флаги запуска Chromium (headless, disable-gpu, no-sandbox).
- **Graceful Shutdown**: Обработка сигналов SIGINT/SIGTERM для корректного завершения HTTP-сервера и очистки процессов.

## Project Layout
```text
/
├── .gemini/               # Документация и правила
├── backend/               # Go Backend API
│   ├── cmd/api/           # Entrypoint
│   ├── internal/
│   │   ├── api/           # Handlers & Middlewares
│   │   ├── config/        # Environment config
│   │   ├── markdown/      # MD Parser logic
│   │   └── pdf/           # Chrome generator & styles
│   └── tests/e2e/         # API integration tests
└── frontend/              # Bun + Vite React App
```

## Deployment
Приложение контейнеризовано с использованием Docker.
- `Dockerfile.backend`: Multi-stage build с установкой Chromium.
- `Dockerfile.frontend`: Сборка Bun и раздача статики через Nginx.
- `docker-compose.yml`: Оркестрация обоих сервисов.
