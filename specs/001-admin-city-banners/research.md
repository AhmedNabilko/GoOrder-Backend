# Research: Admin City Banners

## Decision 1: Reuse existing Bunny-backed storage workflow via shared interface

- **Decision**: Use the existing Bunny upload service through the current storage abstraction (`UploadFile`/`DeleteFile`) instead of introducing a new upload subsystem.
- **Rationale**: The repository already uses Bunny successfully across store/category/city/user flows, including consistent URL generation, error handling, and cleanup behavior.
- **Alternatives considered**:
  - Introduce a new banner-specific storage client: rejected due to duplication and drift risk.
  - Store image binary in database: rejected due to operational overhead and inconsistency with current platform patterns.

## Decision 2: Support multipart create/update with image in same endpoint

- **Decision**: Create/update banner endpoints accept `multipart/form-data` with optional file + scalar fields in a single request.
- **Rationale**: Existing modules (`cities`, `categories`, `store`, `driver`, `user`) already parse multipart and process optional files in the same endpoint, matching feature requirement and reducing client complexity.
- **Alternatives considered**:
  - Separate upload endpoint: rejected because feature explicitly requires single-endpoint upload flow.
  - JSON-only with external image URL input: rejected because it weakens server-side file validation and ownership control.

## Decision 3: Enforce image validation policy consistent with current modules

- **Decision**: Validate file type and size using existing project standards (image MIME allowlist and max upload thresholds consistent with current image handlers).
- **Rationale**: Current handlers consistently enforce content type/extension and max file size checks; keeping the same behavior reduces security and UX variance.
- **Alternatives considered**:
  - No validation beyond content type header: rejected due to spoofing and corrupted upload risks.
  - Banner-specific looser constraints: rejected due to inconsistent API behavior across modules.

## Decision 4: Apply localized response pattern already used in secured handlers

- **Decision**: Resolve language via existing middleware/context, return localized success/error messages through shared response helpers and i18n keys.
- **Rationale**: This aligns with middleware + response usage already present in admin and user-facing handlers and satisfies translated API-message requirements.
- **Alternatives considered**:
  - Hardcoded English strings: rejected (violates localization requirements).
  - Per-handler custom localization mechanism: rejected due to duplication and inconsistency.

## Decision 5: Admin-only management routes + read-only city retrieval for active banners

- **Decision**: Protect management endpoints with existing auth + role middleware; expose read endpoint for city banner consumption that returns active banners only.
- **Rationale**: Matches clarified scope: admin controls lifecycle; city clients consume carousel-ready active data.
- **Alternatives considered**:
  - Admin-only for all endpoints: rejected because client UI needs city banners.
  - Any authenticated role can manage banners: rejected due to explicit admin-only requirement.

## Decision 6: Swagger contract style follows existing annotation and response schema conventions

- **Decision**: Document banner endpoints with established swagger annotation style (tags, security, `Accept-Language`, multipart form fields, request/response examples, standard error shape).
- **Rationale**: Existing generated docs and handlers already use this pattern, ensuring maintainable docs and predictable SDK/client integration.
- **Alternatives considered**:
  - Minimal docs without examples: rejected because feature requires examples for all endpoints.
  - Separate external docs only: rejected because project standard relies on in-repo swagger generation.
