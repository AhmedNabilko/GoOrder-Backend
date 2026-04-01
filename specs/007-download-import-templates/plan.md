# Implementation Plan: Download Import Templates API

**Branch**: `007-download-import-templates` | **Date**: 2026-04-01 | **Spec**: [link](./spec.md)
**Input**: Feature specification from `/specs/007-download-import-templates/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Provide a dedicated GET endpoint for admin users to download a pre-built ZIP archive containing CSV templates for the Catalog Bulk Import feature. The ZIP file is embedded in the binary at compile time using Go's `embed` package, ensuring zero runtime generation overhead. The endpoint requires admin authentication, enforces per-user rate limiting (10/hour), and logs all download attempts for audit.

## Technical Context

**Language/Version**: Go 1.25.0
**Primary Dependencies**: Fiber v2 (HTTP), GORM (ORM), go-playground/validator v10 (validation), zerolog (logging), Viper (config), redis/go-redis/v9 (caching), Go embed (static file embedding)
**Storage**: PostgreSQL 15+ (primary data store), Redis (optional rate-limit cache)
**Testing**: Go standard testing (`go test -v ./...`)
**Target Platform**: Linux server (Docker container)
**Project Type**: Web service (REST API)
**Performance Goals**: Response time < 2 seconds for template download, 99.9% availability
**Constraints**: Rate limit 10 downloads per user per hour, admin-only access, ZIP archive embedded at compile time
**Scale/Scope**: Multi-role delivery application with admin, store owner, driver, customer roles

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

The GoOrder Backend constitution is a template placeholder. No project-specific principles have been defined. The implementation follows the project's existing conventions:

- **Modular Monolith**: Feature fits within the existing `catalogimport` module
- **Code Style**: Follows Go naming conventions, import grouping, and error handling patterns from AGENTS.md
- **Security**: Uses existing RBAC middleware (`RequireAdmin()`), JWT authentication
- **No Constitution Violations**: Feature is a simple addition to an existing module with no architectural changes

## Project Structure

### Documentation (this feature)

```text
specs/007-download-import-templates/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
internal/
├── common/
│   ├── errors/          # AppError types (errors.go)
│   └── responses/       # HTTP response helpers
├── middleware/
│   ├── auth.go          # JWT authentication middleware
│   ├── rbac.go          # Role-based access control (RequireAdmin)
│   └── ratelimit.go     # In-memory rate limiter
└── modules/
    └── catalogimport/
        ├── handlers/
        │   ├── import_handler.go      # Existing import handler
        │   └── template_handler.go    # NEW: template download handler
        ├── service/
        │   └── template_service.go    # NEW: template file serving logic
        └── templates/
            └── templates.zip          # Existing ZIP archive (embedded via go:embed)

cmd/
└── api/
    └── main.go          # Route registration (add new endpoint)
```

**Structure Decision**: Add new handler and service to the existing `catalogimport` module. The ZIP file already exists at `internal/modules/catalogimport/templates/templates.zip` and will be embedded using Go's `embed` package. No new modules or significant structural changes are required.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations. This is a straightforward addition to an existing module.
