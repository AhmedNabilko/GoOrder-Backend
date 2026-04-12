# Research: Category CSV Export

## CSV Streaming in Go Fiber

### Decision
Use Fiber's `c.Context().SetBodyStreamWriter(fiber.StreamWriter)` to stream CSV output directly to the client.

### Rationale
- Fiber supports streaming via `SetBodyStreamWriter` which accepts a `func(w *bufio.Writer)` callback
- This avoids buffering the entire CSV in memory — each batch is written and flushed incrementally
- `bufio.Writer` auto-flushes when buffer fills, but explicit `Flush()` after each row ensures prompt delivery
- The `Transfer-Encoding: chunked` header is set automatically by Fiber when using stream writers

### Alternatives considered
- **Buffer entire CSV in memory**: Rejected — violates the O(1) memory NFR; would fail for large catalogs
- **Write to temp file, then serve**: Rejected — adds disk I/O latency and cleanup complexity; streaming is simpler
- **Use `encoding/csv` writer wrapping `http.ResponseWriter` directly**: Rejected — Fiber's context doesn't expose raw `http.ResponseWriter`; `SetBodyStreamWriter` is the idiomatic Fiber approach

## GORM Server-Side Cursor / Batching

### Decision
Use manual offset-based pagination with raw SQL queries and a fixed batch size of 500 rows, with `LEFT JOIN` on `category_translations` for English names.

### Rationale
- The export requires `LEFT JOIN` on `category_translations` where `field = 'name'` and `lang = 'en'` — this requires raw SQL, not GORM's Preload
- `LIMIT 500 OFFSET n` pagination is compatible with PostgreSQL and simple to implement
- GORM's `FindInBatches` is not suitable here because it operates on GORM models and cannot express raw SQL with JOINs
- A single query per batch with JOINs is more efficient than N+1 Preload queries

### Alternatives considered
- **GORM FindInBatches**: Rejected — does not support raw SQL with JOINs; limited to GORM model queries
- **GORM Preload (N+1)**: Rejected — would issue one query per category for translations; too slow for large datasets
- **PostgreSQL COPY command**: Rejected — requires direct database connection, bypasses GORM abstraction layer
- **Database cursor (DECLARE/FETCH)**: Rejected — requires explicit transaction management; `LIMIT/OFFSET` is simpler and sufficient for this use case

## Client Disconnection Handling

### Decision
Check `ctx.Err()` between each batch iteration in the service layer. If context is cancelled (client disconnected), immediately exit the batching loop.

### Rationale
- Fiber cancels the request context when the client connection drops (broken pipe)
- Checking `ctx.Err() != nil` between batches prevents wasted database queries and memory
- This is a lightweight check that adds no complexity to the batching loop

### Alternatives considered
- **Ignore disconnection**: Rejected — would continue querying the database for a dead client, wasting resources
- **Signal-based detection**: Rejected — `ctx.Err()` is the idiomatic Go approach for context cancellation

## CSV RFC 4180 Compliance

### Decision
Use Go's `encoding/csv` package which is RFC 4180 compliant by default.

### Rationale
- `encoding/csv.Writer` handles quoting of fields containing commas, quotes, or newlines automatically
- It escapes internal double-quotes by doubling them (e.g., `""` for `"`)
- No custom implementation needed — the standard library covers all edge cases from the spec

### Alternatives considered
- **Manual CSV writing**: Rejected — error-prone; standard library already handles edge cases
- **Third-party CSV libraries**: Rejected — `encoding/csv` is sufficient and avoids dependency bloat

## HTTP Response Headers for File Download

### Decision
Set headers manually in the handler before starting the stream:
- `Content-Type: text/csv; charset=utf-8`
- `Content-Disposition: attachment; filename="categories_export_YYYYMMDD_HHMM.csv"`

### Rationale
- Fiber allows setting headers via `c.Set()` before writing the response body
- The filename format uses `time.Now().Format("20060102_1504")` for the timestamp
- `Transfer-Encoding: chunked` is handled automatically by Fiber's stream writer

### Alternatives considered
- **Query parameter for filename**: Not needed — admin-only endpoint; fixed naming is acceptable
- **S3 presigned URL for download**: Rejected — adds unnecessary complexity for a lightweight export
