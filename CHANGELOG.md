# Changelog

All notable changes to this project are documented in this file.

## 2026-12-13

- Commit: Added JSON.md examples, removed ARCH.md, and aligned README.
  - Removed `ARCH.md` and cross-workspace doc links; README documents layout and architecture.
  - Added `JSON.md` with sample request bodies for Postman and REST clients.

- Commit: Fixed Swagger generation after Clean Architecture migration.
  - Added missing `dto` import for address handler swag annotations.
  - Regenerated `docs/` so CI swagger drift check passes.

## 2026-12-12

- Commit: Restructure into Clean Architecture layers.
  - Same layer layout as books-go-api pilot; fine rules in `internal/domain/fine.go` with per-day rate injected in `internal/app/wire.go`; README and ARCH.md updated.

## 2026-11-27

- Commit: Added admin/client roles, ViaCEP, catalog CRUD and client history.
  - Breaking: admin/client JWT roles; client rentals and GET /clients/me/rentals; ViaCEP; admin movie CRUD.

- Commit: Added Movie Rentals Go API with fines and return flow.
  - Chi REST API with JWT auth, movie catalog, rentals with price and due date, return endpoint with per-day overdue fines (FINE_PER_DAY_CENTS); SQLite; Swagger in development; Docker on port 8092; CI and smoke tests; English README.

- Commit: Update project architecture.
  - Refined the project structure and responsibilities to improve maintainability and extensibility.

## 2025-06-28

- Commit: Initial commit.
  - Added project scaffold (README, gitignore, and tooling).

## 2025-06-14

- Commit: Initial commit.
  - Added MIT LICENSE.