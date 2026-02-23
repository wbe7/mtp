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
  - Linter: golangci-lint
  - PDF Generation: `chromedp` (печатает срендеренный HTML в PDF)
  - MD Parsing: `yuin/goldmark`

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
