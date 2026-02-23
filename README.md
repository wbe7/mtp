# Markdown to PDF Converter

Минималистичное веб-приложение для конвертации Markdown в PDF с сохранением стилей GitHub Flavored Markdown.

## Технологический стек
- **Frontend**: React 19, Vite, Bun, Tailwind CSS, Biome.
- **Backend**: Go 1.26, Gin, Zap, golangci-lint.

## Структура проекта
- `frontend/`: Клиентская часть (Bun + Vite).
- `backend/`: API сервис (Go).
- `.gemini/`: Документация и правила разработки.

## Разработка
### Backend
```bash
cd backend
go test ./...
```

### Frontend
```bash
cd frontend
bun install
bun run test
```
