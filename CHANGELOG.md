# Changelog

All notable changes to this project are documented in this file.

## 2026-12-13

- Commit: Removed ARCH.md; architecture documented in README only.
  - Removed `ARCH.md` and cross-workspace doc links; README Structure and Architecture sections document the layout.

- Commit: Regenerated Swagger docs for application DTO paths.
  - Regenerated `docs/` so CI swagger drift check passes after Clean Architecture migration.

## 2026-12-12

- Commit: Restructure into Clean Architecture layers.
  - Slim layout: `domain`, `application`, `infrastructure/http`, and `internal/app/wire.go`; removed `internal/features` and `internal/common`; ARCH.md and README updated.

## 2026-11-27

- Commit: Added CORS support and restricted Swagger to development.
  - Chi cors middleware (permissive in development, CORS_ALLOWED_ORIGINS otherwise). Swagger routes registered only when APP_ENV=development.

- Commit: Renamed project to hello-go-api.
  - Updated Go module path, imports, Swagger metadata, and CI container name to match the repository name.

- Commit: Updated CI workflow.
  - Bumped actions/checkout to v5 to align with Node.js 24 runners and remove deprecation warnings.

- Commit: Added Go REST API with Swagger, Docker, Kiri, CI, tests and documentation.
  - Chi REST API with Swagger and unit tests; multi-stage Docker image and Kiri/Docker Compose; structured request logging; GitHub Actions CI (test, swagger drift, docker smoke); E2E smoke script; CHANGELOG from project start; English README.

- Commit: Update project architecture.
  - Refined the project structure and responsibilities to improve maintainability and extensibility.

## 2023-11-18

- Commit: update dev dependencies.
  - Refreshed dependency versions and related build configuration to keep the project current.

## 2023-08-10

- Commit: upgrade to nestjs.
  - Applied the change described by this commit and integrated it into the project history.

## 2023-06-10

- Commit: update project to typescript.
  - Applied the change described by this commit and integrated it into the project history.

- Commit: update project.
  - Applied the change described by this commit and integrated it into the project history.

## 2021-07-28

- Commit: First commit.
  - Established the initial project structure and baseline implementation.