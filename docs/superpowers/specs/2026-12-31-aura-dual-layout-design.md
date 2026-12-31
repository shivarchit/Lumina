# Aura dual home layouts — Capsule + Tiles (2026-12-31)

## Intent
User rejected the classic hero as "too robotic/brutal". Five mockups explored
(canvas https://claude.ai/artifact/8ZBNFaY7v74fN4VUyXz26T); user picked 4
(Capsule lava lamp) and 5 (Painted tiles) and asked to ship **both**, letting
the app user choose at runtime.

## Goals
- Two new home ("light" tab) layouts matching mockups 4 and 5.
- In-app picker; persists across launches.
- No engine (Lumina-TUI) changes.

## Non-goals
- Per-device live color polling for tiles (engine lacks batch state).
- Redesigning scenes/timer/themes/manage sheets — unchanged.

## Approaches
- A. Fork the whole app into layout variants — rejected, triple maintenance.
- B. Swap only the hero/center of showHome per layout, keep sheets + nav —
  **picked**: smallest diff, all plumbing (paint, sync, timer) shared.
- C. Separate APK flavors — rejected, absurd.

## Decisions
- Layout stored in Fyne `Preferences` key `layout` (`classic|capsule|tiles`);
  engine Config untouched (struct lives in external module).
- Picker: new LAYOUT section in the themes sheet.
- Capsule: custom widget (rounded rect + bottom-anchored fill + 4 animated
  "lava" circles + numeral), vertical drag = brightness, same send path as
  dragField. Fyne has no clipping, so blob travel is constrained inside the
  fill with margins.
- Capsule home keeps header chips; right column = power / kelvin / sleep /
  color squares (kelvin + color jump to light sheet, sleep to timer tab);
  bottom = scene chips + nav row.
- Tiles: scrollable overview — device tiles (2-col grid, tile tinted by last
  color for the selected device, neutral otherwise), group tiles, 3 scene
  gradient cards, sleep-timer card, nav at bottom. Tile tap selects, ON/OFF
  word on tile toggles power.
- Other tabs (scenes/timer/themes) keep the classic hero behind their sheets
  in all layouts — only the light tab differs.

## Left to builder
Blob motion constants, square sizes, exact tints.
