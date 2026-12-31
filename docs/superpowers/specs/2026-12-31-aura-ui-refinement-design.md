# Aura mobile UI refinement — design

Board (screenshots, audit, decisions): https://claude.ai/artifact/NqN5TZaqVmFFxsw9eNVun1

## Intent
Make the shipped Aura screens better and more minimal without changing the
app's architecture. Subtract noise, enforce touch/contrast discipline, keep
the identity (screen-is-the-bulb, mono type, OLED black).

## Goals
- Remove header tech noise (IP line), emoji glyphs, idle timer dash.
- Touch targets and feedback: bigger word hit areas, tap flash, named device
  chips instead of ~10dp dots, larger timer presets.
- Contrast floor: raise dim-text alpha; grow the tiniest labels.
- State never shown by colour alone: ● marker on active chip/scene/theme.
- Light sheet: COLOR slider always visible with KELVIN / PRESETS / COLOR labels.
- Manage: group composer moves under GROUPS (kills the empty middle).
- Glow reads: slightly stronger glow curve; the SLIDE hint hides after the
  first drag (the live glow response teaches the gesture).

## Non-goals / rejected
- "Nothing but light" overhaul (one-scroll sheet, tap-numeral power): rejected
  on the board — gesture conflicts, illegible off state, bigger diff for worse UX.
- Engine (Lumina-TUI) changes. Scene marker persists in-session only, seeded
  from config.LastScene; writing it back needs a core API that doesn't exist yet.
- Open bloom animation, haptics: deferred (low severity).

## Approaches considered
A refine-in-place (chosen) · B one-sheet overhaul (rejected, see board) ·
C compliance-only fixes (rejected: leaves studio-pass wins on the table).

## How
All in mobile/: main.go (screens), widgets.go (word tap flash + hit area),
theme.go (labels, colDim), ambient.go (glow curve). Verified by the emulator
screenshot loop used for the audit.
