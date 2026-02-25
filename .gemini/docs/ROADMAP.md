# Roadmap: Markdown to PDF

## Overview
Разработка MVP проекта разбита на небольшие тестируемые фазы (Phase 1-5).

## Phase 1: Project Scaffold
*   [x] Initialize Git repository.
*   [x] Set up Go module for `backend/`.
*   [x] Set up Bun + Vite + React structure for `frontend/`.
*   [x] Configure linters (Biome, golangci-lint).
*   [x] Create basic Hello World for both API and Frontend.
*   [ ] Set up backend configuration (`cleanenv`).
*   [ ] Configure base Gin middlewares (CORS, Logger/Zap, Recovery).

## Phase 2: Core Backend Operations (Decomposed for Safety)
*   **Phase 2A: Safe Parsing Pipeline**
    *   [x] Integrate `yuin/goldmark` for parsing MD to HTML.
    *   [ ] Integrate `microcosm-cc/bluemonday` for strict HTML sanitization (prevent XSS/SSRF).
*   **Phase 2B: PDF Generation Service**
    *   [x] Integrate `chromedp` for Headless Print-to-PDF generation.
    *   [ ] Implement Worker Pool / Concurrency Limits to prevent OOM/DDoS.
    *   [ ] Implement strict context timeouts for PDF rendering.
    *   [ ] Verify Graceful Shutdown and cleanup of zombie Chrome processes.
*   **Phase 2C: API Operations**
    *   [x] Create Gin endpoint `POST /api/convert`.
    *   [ ] Add Request Body size limit (Max 5MB).
    *   [ ] Add `/api/health` validation endpoint.
    *   [x] Write strict unit tests for PDF generator and endpoints.

## Phase 3: Frontend Implementation
*   [x] Set up Tailwind CSS configuration.
*   [x] Build UI (Editor / File Uploader).
*   [x] Connect Frontend UI to `POST /api/convert` endpoint (Blob download).

## Phase 4: Polish & Styling
*   [x] Inject GitHub Flavored Markdown CSS into backend HTML templates so the PDF looks beautiful.
*   [x] Refine React UI (Colors, micro-animations, loading states, glassmorphism).

## Phase 5: Delivery & Acceptance
*   [ ] End-to-end tests and walkthrough.
*   [ ] Dockerize the application.
*   [ ] Update architecture documentation if needed.
