# Repository Guidelines

## Project Structure & Module Organization
- This repository currently contains design and planning docs in the root (e.g., `README.md`, `AirPaste_FinalPlan.md`, `airpaste_frontend_design.md`).
- Tooling notes live in `DEV_TOOLS_SETUP.md`; internal Trae metadata is in `.trae/`.
- Planned code layout (per the final plan) is:
  - `cmd/airpaste/` for the main server entrypoint
  - `internal/` for core services (clipboard store, quota, storage)
  - `pkg/` for reusable packages
- Runtime data is expected under `/data/` (e.g., `/data/uploads`, `/data/objects`) when the server is implemented.

## Build, Test, and Development Commands
- No build or test scripts are committed yet; add them alongside the first code drop.
- Expected Go build command once a module exists: `go build ./...`.
- Expected Docker workflow once a `Dockerfile` exists:
  - `docker build -t airpaste .`
  - `docker run -p 8080:8080 -v $(pwd)/data:/data airpaste`
- Frontend commands will depend on the chosen tooling (the design doc assumes React + TypeScript).

## Coding Style & Naming Conventions
- Go: use `gofmt` formatting and idiomatic Go naming (CamelCase for exported, lowerCamel for unexported).
- TypeScript/React (if added): use PascalCase for components and `*.tsx` for React UI.
- Keep file names descriptive and aligned with module responsibility (e.g., `quota_manager.go`).

## Testing Guidelines
- Tests are not present yet. When adding Go tests, use the standard `*_test.go` naming.
- The tooling doc notes Playwright availability; place e2e tests under a clear folder such as `tests/e2e/` if adopted.

## Commit & Pull Request Guidelines
- No Git history is available here, so no established commit convention.
- Use concise, imperative subjects until a standard is defined (e.g., `add quota manager skeleton`).
- PRs should summarize scope, list key files/areas touched, and include screenshots for UI changes.

## Security & Configuration Notes
- The system is designed for LAN use and explicitly avoids public exposure and user auth; keep deployments on trusted networks.
- Respect the memory/disk limits and TTL-based cleanup described in `README.md` when implementing storage.
