## 2024-05-22 - Sentinel initialized

## 2026-02-03 - Missing Rate Limiting Implementation
**Vulnerability:** The `/signal` endpoint was exposed without rate limiting, despite documentation/memory suggesting otherwise.
**Learning:** Verified implementation details against memory/docs. Trust code, not memory. Fiber middleware must be explicitly applied.
**Prevention:** Added regression test `internal/signal/server_security_test.go` to enforce rate limiting policies.
