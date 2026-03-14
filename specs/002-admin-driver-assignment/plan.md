# Implementation Plan: Admin Driver Assignment

**Branch**: `002-admin-driver-assignment` | **Date**: 2026-03-15 | **Spec**: [specs/002-admin-driver-assignment/spec.md](spec.md)
**Input**: Feature specification from `/specs/002-admin-driver-assignment/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Enable admins to configure drivers (city, order limit, commission, vehicle details) and allow drivers to toggle their online status, using a separate `driver_profiles` table, strict i18n translations, and profile endpoint extensions.

## Technical Context

<!--
  ACTION REQUIRED: Replace the content in this section with the technical details
  for the project. The structure here is presented in advisory capacity to guide
  the iteration process.
-->

**Language/Version**: Go 1.21+  
**Primary Dependencies**: Fiber v2, GORM, go-playground/validator v10, Redis  
**Storage**: PostgreSQL 15+  
**Testing**: Go testing (colocated, table-driven)  
**Target Platform**: Linux server, Containerized (Docker)
**Project Type**: Backend Web API Service  
**Performance Goals**: < 1s for online status toggles, fast eager loads of driver profiles  
**Constraints**: All strings strictly translated (i18n cached returning `AppError` responses)  
**Scale/Scope**: Expanding core `user` and `admin` modules with isolated `driver_profiles`

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Pass**: Modular Monolith Architecture (Modifications placed in existing driver/admin/user modules or their respective logic boundaries).
- **Pass**: Layered Design Boundary (`handlers -> service -> repository -> database model` applied).
- **Pass**: Security-First (Changes are guarded by RBAC middlewares).
- **Pass**: Testing Standards (Colocated tests planned).
- **Pass**: API & Code Standards (`/api/v1` routes and Conventional Commits structured).

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)
<!--
  ACTION REQUIRED: Replace the placeholder tree below with the concrete layout
  for this feature. Delete unused options and expand the chosen structure with
  real paths (e.g., apps/admin, packages/something). The delivered plan must
  not include Option labels.
-->

```text
internal/
├── modules/
│   ├── driver/
│   │   ├── dto/
│   │   ├── models/
│   │   ├── repository/
│   │   ├── service/
│   │   └── handlers/
│   ├── admin/
│   │   ├── dto/
│   │   └── handlers/
│   └── user/
│       └── handlers/
└── migrations/
    └── 20260315000000_create_driver_profiles.sql
```

**Structure Decision**: Extend the core modular monolith structure within the existing `driver` module (for status endpoints and core entity logic), `admin` module (for configuration endpoints), and `user` module (profile payload extension), injecting a new database migration.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| *None*    | *N/A*      | *N/A*                               |
