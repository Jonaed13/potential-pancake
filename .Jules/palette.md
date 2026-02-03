## 2024-03-24 - [Micro-UX Improvements to TUI Config]
**Learning:** TUI configuration interfaces often lack visual affordances found in GUI settings menus. Users need immediate feedback on what actions are available and the boundaries of valid inputs. Adding explicit bounds checking (clamping) and visual indicators for boolean states (ON/OFF vs True/False) significantly improves confidence.
**Action:** When designing TUI configuration screens, always include:
1. Visible key hints (e.g., "[←/→] Adjust").
2. Explicit visual states for toggles (Color-coded ON/OFF).
3. "Invisible" safety rails (clamping values) to prevent invalid configurations.

## 2024-05-22 - [TUI Footer Discoverability]
**Learning:** In multi-mode TUIs, global hotkeys (like 'P'ause or 'C'onfig) often get lost if the footer only shows mode-specific controls. This leads to features feeling "hidden". Using high-contrast colors to separate the Key (e.g., Cyan) from the Action (e.g., Pink) significantly improves scannability in dense information displays.
**Action:** Always verify that critical global hotkeys are visible in ALL UI modes, not just the default one. Use color to create a visual hierarchy in the footer.
