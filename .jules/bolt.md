## 2025-05-23 - Solana RPC Batching
**Learning:** `getTokenAccountsByOwner` on Solana allows fetching ALL accounts for a program ID (e.g. Token Program). Using this to fetch all balances at once is significantly faster than N individual calls for each mint.
**Action:** Always prefer `GetAllTokenAccounts` (programId filter) over looping `GetTokenAccountsByOwner` (mint filter) when monitoring multiple positions.
