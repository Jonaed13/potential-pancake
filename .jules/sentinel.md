## 2024-05-22 - Sentinel initialized

## 2024-05-23 - Hardcoded Secrets in Config
**Vulnerability:** Hardcoded API keys found in `config/config.yaml` for RPC and WebSocket URLs.
**Learning:** Even if the intention is to use env vars, developers might hardcode keys in config files for convenience, leading to leaks if committed. Helper methods for URL construction must handle empty base URLs gracefully to avoid creating broken URLs like `?api_key=...`.
**Prevention:** Sanitize tracked config files. Enforce API key injection via helper methods that combine base URL (config) and Key (env). Add pre-commit checks or CI scanners for secrets.
