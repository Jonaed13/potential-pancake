## 2024-05-23 - Batch RPC Calls for Token Accounts
**Learning:** `getTokenAccountsByOwner` on Solana supports filtering by `programId` instead of `mint`. This allows fetching *all* token accounts for a wallet in a single RPC call, rather than making N calls for N tokens. This is a massive optimization for monitoring positions.
**Action:** When monitoring multiple on-chain resources, always check if the RPC method supports a "fetch all" or filter-based query to batch requests.

## 2024-05-23 - Performance of Integer Parsing
**Learning:** `fmt.Sscanf` is significantly slower (approx 5-10x) than `strconv.ParseUint` for parsing simple integers from strings. In high-frequency paths (like parsing RPC JSON responses), always use `strconv`.
**Action:** Audit codebase for `fmt.Sscanf` usage in hot paths and replace with `strconv`.
