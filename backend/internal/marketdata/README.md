# Market data provider integration

Implement provider adapters against the normalized interfaces in `provider.go`.

Rules:
- Do not guess response JSON field names. Capture authenticated, sanitized responses and write fixture-based tests.
- Respect provider quotas and pagination.
- Apply request timeout and retry only transient errors (429/5xx/network).
- Store source provider and adjustment mode per OHLCV series.
- Do not fallback silently if symbol mapping or adjustment mode differs.
- Treat missing/stale bars as unavailable, not zero-valued data.
