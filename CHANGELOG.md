# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/2.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased] - 2026-12-17

- Remove Rustywind
- Arhitecture change from handler/repository/service to domain/usecase
- Added sqlc for SQL generation
- Dependencies are fixed in package.json

## [Unreleased]

- Initial Go template with HTMX, AlpineJS, Postgres.
- Added modal, toast and component AlpineJS components.
- Authentication added via Google.
- `users` and `sessions` sql table for user management.
- File logger added with debug argument.
- Justfile added with formatting included rustywind for tailwindcss.
- Added `clock` package for universal UTC access.
- Added `sse` example with HTMX.
