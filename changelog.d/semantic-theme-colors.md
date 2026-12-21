### Added

- Add semantic theme colors (`core.ThemeColor`, `core.Color*`, `ui.Color*`) usable directly in `core.Style`. (#5162, #5164 by @oneo-me)
- Add `core.HStack`, `core.VStack`, `core.ZStack` (`core.DisplayOverlay`), `core.Spacer`, and reactive `core.Format`. (#5162, #5164 by @oneo-me)

### Changed

- Breaking: Widen `core.Color` to `uint64` so `core.Style` fields accept semantic theme colors directly. (#5162, #5164 by @oneo-me)

### Removed

- Breaking: Remove `ui.HStack` and `ui.Spacer` in favor of `core.HStack` and `core.Spacer`. (#5162, #5164 by @oneo-me)
- Breaking: Remove `ui.Text`, `ui.Textf`, `ui.TextSignal`, and `ui.Tabular` in favor of `core.Text` and `core.Format`. (#5162, #5164 by @oneo-me)
- Breaking: Remove `ui.Icon`, `ui.IconOf`, and `ui.Inherited` in favor of `core.Icon` and `core.Text`. (#5162, #5164 by @oneo-me)
- Breaking: Remove `ui.Colored`, `ui.Filled`, and `ui.Fixed` in favor of semantic colors on `core.Style`. (#5162, #5164 by @oneo-me)
