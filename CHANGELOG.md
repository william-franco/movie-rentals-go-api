# Changelog

All notable changes to this project are documented in this file.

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