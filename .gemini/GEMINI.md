# Markdown to PDF - Project Rules (GEMINI.md)

> **CRITICAL**: This is the MASTER RULE BOOK for the project.
> **CONTEXT**: Architecture is in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).
> **PROGRESS**: Roadmap and Status are in [docs/ROADMAP.md](docs/ROADMAP.md).
> **TIP**: Check `.gemini/walkthroughs/` for context on completed phases.

## 1. Development Strategy
*   **Branching**: `git checkout -b feature/phase-N-desc`.
*   **Strict TDD**: Write tests -> Fail -> Write Code -> Pass.
*   **Artifacts**: Save `.gemini/walkthroughs/phaseN.md` at end of each phase.

## 2. Engineering Standards
*   **Error Handling**: Never panic. Return errors.
*   **Security**: No secrets in Git. No `.env` in repository.
*   **Git Hygiene**: Use Conventional Commits (`feat:`, `fix:`, `refactor:`).

## 3. AI Developer Protocol
1. Read `.gemini/docs/ROADMAP.md` for "Current Focus".
2. Check `.gemini/walkthroughs/` for past context.
3. Read `.gemini/docs/ARCHITECTURE.md` for design details.

**⚠️ Stop Signals**:
STOP and ask if:
- Multiple valid approaches exist.
- API spec is ambiguous.
- Library is deprecated.
- Tests fail after 3 attempts.
- You are unsure about architectural decisions.
