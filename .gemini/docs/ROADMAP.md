# Roadmap: Markdown to PDF

## Overview
Разработка MVP проекта разбита на небольшие тестируемые фазы (Phase 1-5).

## Phase 1: Project Scaffold
*   [x] Initialize Git repository.
*   [x] Set up Go module for `backend/`.
*   [x] Set up Bun + Vite + React structure for `frontend/`.
*   [x] Configure linters (Biome, golangci-lint).
*   [x] Create basic Hello World for both API and Frontend.

## Phase 2: Core Backend Operations
*   [ ] Integrate `yuin/goldmark` for parsing MD to HTML.
*   [ ] Integrate `chromedp` for Headless Print-to-PDF HTML to PDF generation.
*   [ ] Create Gin endpoint `POST /api/convert`.
*   [ ] Write strict unit tests for PDF generator.

## Phase 3: Frontend Implementation
*   [ ] Set up Tailwind CSS configuration.
*   [ ] Build UI (Editor / File Uploader).
*   [ ] Connect Frontend UI to `POST /api/convert` endpoint (Blob download).

## Phase 4: Polish & Styling
*   [ ] Inject GitHub Flavored Markdown CSS into backend HTML templates so the PDF looks beautiful.
*   [ ] Refine React UI (Colors, micro-animations, loading states).

## Phase 5: Delivery & Acceptance
*   [ ] End-to-end tests and walkthrough.
*   [ ] Update architecture documentation if needed.
