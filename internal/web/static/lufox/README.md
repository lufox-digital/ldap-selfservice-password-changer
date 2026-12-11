# Lufox logo

Shown in the page header when `BRANDING_THEME=lufox` and `BRANDING_DIR` supplies no `logo.webp`. A `logo-dark.webp` alone replaces only `logo-dark.svg` in dark mode, as it replaces only the stock dark logo in the default look.

- `logo.svg` is `lufox_horizontal_schwarz-blau.svg` (light surfaces).
- `logo-dark.svg` is `lufox_horizontal_blau-weiss.svg` (dark surfaces).

Both are copied unchanged from the Lufox brand package (lufox-branding skill 0.5.2, `assets/logos/`). The brand rules forbid redrawing or recolouring them.

# Lufox icons

Under the preset the icons are Material Symbols Rounded, filled (`FILL 1`), weight 400, as the brand rules prescribe. `internal/web/templates/atoms/icons-lufox.html` holds them as inline SVG; it replaces each block of `icons.html` with the same name. Three icons are built in TypeScript and switch on `data-brand="lufox"`: the error mark in `error-utils.ts` (`warning`) and the unmet and met markers of the password checklist in `policy-ui.ts` (`radio_button_unchecked`, `check_circle`). The preset's footer links to GitHub by text only, so no GitHub mark is left to replace.

The path data is copied unchanged from `@material-symbols/svg-400` 0.50.0 (npm tarball sha256 `7158e53f795359023fd0830081c2341cbc653833514180474600272ba8c7e7fb`, integrity as published by the registry). License: Apache-2.0, copy in `LICENSE-Material-Symbols.txt` beside this file, embedded in the binary and served at `/static/lufox/LICENSE-Material-Symbols.txt`.

| Used by              | Source file                               | sha256                                                             |
| -------------------- | ----------------------------------------- | ------------------------------------------------------------------ |
| `EyeSlashIcon`       | `rounded/visibility_off-fill.svg`         | `72c4a52bfa917ff6743fb0f295238b5c7d27e2e051e67ebb1c204b57dfe67f6e` |
| `EyeIcon`            | `rounded/visibility-fill.svg`             | `e4dd93587e518bcb107ce29e30b8bf475335ad8d51d1f657b5eef98f93a2b274` |
| `LoadingIcon`        | `rounded/progress_activity-fill.svg`      | `fb3213b31218f8e31b42339634dea393403e325bd39196e8141703949aca7511` |
| `CheckIcon`          | `rounded/check-fill.svg`                  | `2f7c9eb41873c85f3fce5233ed88e2cefc7b54d97b22653aeef6f711c3a0f9c8` |
| `SunIcon`            | `rounded/light_mode-fill.svg`             | `55604d915606143a65a0e80b25fb7428ed0fac5301ae31cdc68467d7398ce422` |
| `MoonIcon`           | `rounded/dark_mode-fill.svg`              | `af68e2bada0ef2ef913296de0a7f513ecfb2c6f3d439c75f1a4a9c3d08f7990c` |
| `ComputerIcon`       | `rounded/desktop_windows-fill.svg`        | `bcd62e3e1618f85400bad4c6b2a848b34841dc618487dce4dff4a3eb22a34181` |
| `HelpIcon`           | `rounded/help-fill.svg`                   | `30836cd1104fcf41b53bb174e29ba47d442d12b3f1db6333c7fd09c472e99c01` |
| `Squares2x2Icon`     | `rounded/density_medium-fill.svg`         | `29bc9edc455eff537ff44649ae8d3e977cb1fe4e56ef16172bbe393c5a0c6285` |
| `SquaresPlusIcon`    | `rounded/density_small-fill.svg`          | `7713354cbd940f4d238ea23ec58377d6d8011541b22b6be9bd9607833ba3beca` |
| `SparklesIcon`       | `rounded/star_shine-fill.svg`             | `a33e91ed216f485b7d3cf9c3202fc1f1f02fe92e26dc0bb3e3897e1ace291ed2` |
| `ErrorIcon`          | `rounded/warning-fill.svg`                | `e0d97de809404355e7da22db90f2bc1e47606c9a372a6c8f8ba0ca88f9aed9dc` |
| `policy-ui.ts` unmet | `rounded/radio_button_unchecked-fill.svg` | `d2674279d8e272cabcbd64eff68d800a720949ab742a0135bde05613d1fad307` |
| `policy-ui.ts` met   | `rounded/check_circle-fill.svg`           | `308b1d7d07efeb324db4aea38f5796826dc5bf9683e18c0ba34c5f6b6d409590` |
| `error-utils.ts`     | `rounded/warning-fill.svg`                | `e0d97de809404355e7da22db90f2bc1e47606c9a372a6c8f8ba0ca88f9aed9dc` |
