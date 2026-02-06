## 2024-03-24 - [Micro-UX Improvements to TUI Config]
**Learning:** TUI configuration interfaces often lack visual affordances found in GUI settings menus. Users need immediate feedback on what actions are available and the boundaries of valid inputs. Adding explicit bounds checking (clamping) and visual indicators for boolean states (ON/OFF vs True/False) significantly improves confidence.
**Action:** When designing TUI configuration screens, always include:
1. Visible key hints (e.g., "[←/→] Adjust").
2. Explicit visual states for toggles (Color-coded ON/OFF).
3. "Invisible" safety rails (clamping values) to prevent invalid configurations.

## 2024-05-22 - [Contextual Help in TUI Config]
**Learning:** Users struggling with "magic numbers" (like thresholds or multipliers) in text-based config screens benefit significantly from immediate, contextual explanations displayed alongside the active selection. This pattern reduces the cognitive load of remembering what each setting does.
**Action:** Implement a `Descriptions` slice parallel to `Fields` in config modals and render the description of the `Selected` item prominently (e.g., in italics below the options).
