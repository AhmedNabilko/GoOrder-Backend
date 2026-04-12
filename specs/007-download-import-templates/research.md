# Research: Download Import Templates API

## Research Summary

This document resolves all technical decisions for implementing the Download Import Templates API endpoint.

## Decision 1: Static File Embedding

**Decision**: Use Go's `embed` package to embed the ZIP file at compile time.

**Rationale**:
- The ZIP archive is small (<10KB) and does not change at runtime
- `go:embed` is part of the Go standard library (no external dependencies)
- Eliminates filesystem I/O at runtime, improving performance
- Ensures the binary is self-contained and portable
- Already have `templates.zip` at `internal/modules/catalogimport/templates/templates.zip`

**Alternatives considered**:
- **Read from filesystem at runtime**: Rejected because it introduces file path management complexity and potential deployment issues (file might be missing from container)
- **Generate ZIP at runtime**: Rejected per FR-004 (pre-built, no runtime generation)
- **External storage (S3)**: Rejected as overkill for a static, infrequently changing file

**Usage Pattern**:
```go
import "embed"

//go:embed templates/templates.zip
var templatesZip []byte
```

## Decision 2: Rate Limiting Strategy

**Decision**: Extend the existing in-memory rate limiter pattern with a user-ID-based key.

**Rationale**:
- Existing `middleware.RateLimiter` uses IP-based keying
- FR-012 requires per-user rate limiting (10 downloads per hour)
- User ID is available from `c.Locals("userID")` after auth middleware
- Simple in-memory implementation is sufficient for single-instance deployment

**Alternatives considered**:
- **Use existing IP-based rate limiter**: Rejected because different users behind the same NAT would share limits
- **Redis-backed rate limiter**: Considered but adds complexity; in-memory is sufficient for MVP
- **Token bucket algorithm**: Rejected as overkill for simple fixed-window counting

**Implementation**:
Create a new rate limiter middleware or handler-level check that uses user ID as the key, with 10 requests per 1-hour window.

## Decision 3: Logging Approach

**Decision**: Use zerolog (existing logging library) to log download attempts.

**Rationale**:
- FR-011 requires logging all download attempts (success and failure)
- zerolog is already used throughout the project
- Structured logging provides user ID, timestamp, and result status

**Alternatives considered**:
- **Database audit log table**: Rejected as overkill for MVP; application logs can be aggregated by log management system
- **Custom logging**: Rejected in favor of using existing zerolog infrastructure

**Log Fields**:
- `user_id`: UUID of the authenticated user
- `timestamp`: ISO 8601 timestamp
- `status`: "success" | "forbidden" | "unauthorized" | "rate_limited"
- `ip`: Client IP address
- `action`: "download_import_templates"

## Decision 4: Endpoint Path

**Decision**: `/api/v1/admin/catalog/import/templates` (GET)

**Rationale**:
- FR-001 specifies this exact path
- Follows existing admin route pattern: `/api/v1/admin/...`
- Nested under the catalog import namespace for logical grouping

**Alternatives considered**:
- `/api/v1/admin/templates/import`: Rejected as less intuitive grouping
- `/api/v1/catalog/templates`: Rejected because it lacks admin prefix

## Decision 5: Response Format

**Decision**: Return ZIP binary directly with appropriate headers.

**Rationale**:
- FR-006 specifies `Content-Type: application/zip`
- FR-007 specifies `Content-Disposition: attachment; filename="catalog_import_templates.zip"`
- Simple, standard approach for file downloads

**Alternatives considered**:
- **Base64 encoded JSON**: Rejected as non-standard for file downloads
- **Pre-signed S3 URL**: Rejected because the file is embedded, not stored externally

## Decision 6: Error Response Codes

**Decision**: Use standard HTTP status codes with consistent JSON error responses.

**Status Codes**:
- `200 OK`: Successful download with ZIP attachment
- `401 Unauthorized`: Missing or invalid authentication token
- `403 Forbidden`: Authenticated user lacks admin role
- `429 Too Many Requests`: Rate limit exceeded (10 downloads/hour)

**Error Response Format** (consistent with existing project):
```json
{
  "success": false,
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Too many requests. Please try again later."
  }
}
```

## Summary

All technical decisions leverage existing project infrastructure:
- **Embed**: Go standard library for static file embedding
- **Rate Limiting**: Extend existing in-memory pattern with user-ID key
- **Logging**: zerolog (already in project)
- **Auth/RBAC**: Existing `middleware.AuthMiddleware` and `middleware.RequireAdmin()`
- **Error Handling**: Existing `errors.AppError` and `responses.Error()`
- **Response Format**: Fiber's `c.Download()` for binary file delivery

No new dependencies are required for this feature.
