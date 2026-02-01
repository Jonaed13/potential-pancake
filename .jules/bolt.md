## 2024-05-23 - fmt.Sscanf vs strconv.ParseUint
**Learning:** `fmt.Sscanf` is significantly slower (~26x in benchmarks) than `strconv.ParseUint` for parsing simple integers, due to reflection and format string parsing overhead.
**Action:** Use `strconv` for parsing numeric values in hot paths, especially in RPC response handlers where thousands of parsing operations occur.
