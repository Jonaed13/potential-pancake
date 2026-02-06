## 2024-05-22 - Sentinel initialized

## 2024-05-22 - Unauthenticated Remote Signal Injection
**Vulnerability:** The signal server endpoint `/signal` was exposed on `0.0.0.0` by default without any authentication, allowing remote attackers to inject fake trading signals and drain the wallet if the port was accessible.
**Learning:** Default configurations favoring "ease of use" (like binding to 0.0.0.0) can create critical risks when combined with missing authentication layers.
**Prevention:** Always enforce authentication on operational endpoints, even if intended for local use. Use fail-secure defaults (randomly generated keys) when configuration is missing.
