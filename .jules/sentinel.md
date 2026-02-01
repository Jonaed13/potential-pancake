## 2024-05-22 - Sentinel initialized

## 2026-02-01 - Missing Rate Limiting on Signal Endpoint
**Vulnerability:** The `/signal` endpoint was lacking rate limiting, contrary to documentation/memory, exposing the application to DoS attacks.
**Learning:** Code is the only source of truth. Features mentioned in documentation or memory might be missing or regressed.
**Prevention:** Implemented `gofiber/fiber/v2/middleware/limiter` with a strict limit (5 req/sec) and added a regression test.
