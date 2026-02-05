## 2024-05-22 - Sentinel initialized

## 2026-02-05 - Missing Authentication on Signal Endpoint
**Vulnerability:** The /signal endpoint was unauthenticated, allowing arbitrary trade injection.
**Learning:** "Localhost only" is insufficient for financial apps. Fail-Secure defaults (random key generation) prevent accidental exposure when config is missing.
**Prevention:** Enforce mandatory authentication on all command/control endpoints.
