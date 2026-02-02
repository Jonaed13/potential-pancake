## 2024-05-22 - Sentinel initialized

## 2026-02-02 - Missing Security Features
**Vulnerability:** Rate limiting was completely missing from the signal server, despite expectations.
**Learning:** Critical security features can be lost or omitted even when documentation/memory suggests they exist. Codebase auditing is essential.
**Prevention:** Added `internal/signal/server_security_test.go` to enforce rate limiting existence and prevent future regression.
