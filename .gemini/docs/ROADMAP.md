# Roadmap: Markdown to PDF

## Phase 1: Project Scaffold
*   [x] Initialize Git repository.
*   [x] Set up Go module for `backend/`.
*   [x] Set up Bun + Vite + React structure for `frontend/`.
*   [x] Configure linters (Biome, golangci-lint).
*   [x] Create basic Hello World for both API and Frontend.
*   [x] Set up backend configuration (`cleanenv`).
*   [x] Configure base Gin middlewares (CORS, Logger/Zap, Recovery).

## Phase 2: Core Backend Operations
*   **Phase 2A: Safe Parsing Pipeline**
    *   [x] Integrate `yuin/goldmark` for parsing MD to HTML.
    *   [x] Integrate `microcosm-cc/bluemonday` for HTML sanitization.
*   **Phase 2B: PDF Generation Service**
    *   [x] Integrate `chromedp` for Headless Print-to-PDF.
    *   [x] Implement Worker Pool / Concurrency Limits.
    *   [x] Implement strict context timeouts for PDF rendering.
    *   [x] Verify Graceful Shutdown and cleanup.
*   **Phase 2C: API Operations**
    *   [x] Create Gin endpoint `POST /api/convert`.
    *   [x] Add Request Body size limit (Max 5MB).
    *   [x] Add `/api/health` validation endpoint.
    *   [x] Write strict unit and E2E tests.

## Phase 3: Frontend Implementation
*   [x] Set up Tailwind CSS configuration.
*   [x] Build UI (Editor / File Uploader).
*   [x] Connect Frontend UI to `POST /api/convert` endpoint.

## Phase 4: Polish & Styling
*   [x] Inject GitHub Flavored Markdown CSS into backend.
*   [x] Refine React UI (Colors, micro-animations, loading states).

## Phase 5: Delivery & Acceptance
*   [x] End-to-end tests and walkthrough.
*   [x] Dockerize the application.
*   [x] Update architecture documentation.
*   [x] Final quality audit and delivery.
