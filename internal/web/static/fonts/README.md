# Fonts of the Lufox theme

Loaded only when `BRANDING_THEME=lufox`; the default theme uses the system font stack and requests none of these files.

| File                                    | Font                                                 | Source                                                   |
| --------------------------------------- | ---------------------------------------------------- | -------------------------------------------------------- |
| `manrope-latin-wght-normal.woff2`       | Manrope, variable weight 200–800, Latin subset       | npm `@fontsource-variable/manrope@5.3.2`, `files/`       |
| `ibm-plex-sans-latin-wght-normal.woff2` | IBM Plex Sans, variable weight 100–700, Latin subset | npm `@fontsource-variable/ibm-plex-sans@5.3.1`, `files/` |

Both packages were checked against their registry `sha512` integrity before the files were copied unchanged. Both fonts are under the SIL Open Font License 1.1; the licence texts from the packages are `OFL-Manrope.txt` and `OFL-IBM-Plex-Sans.txt`, embedded in the binary with the fonts and served below `/static/fonts/`.

sha256 of the copied files:

```text
e2291e842cf5af167122a22881a740c7f2dda7716f1e8cd76680264f4a859470  fonts/ibm-plex-sans-latin-wght-normal.woff2
8c2def024c1bf31aacf3624ae3c4d701269b4ec3dc765c04830839f0d36b2d9e  fonts/manrope-latin-wght-normal.woff2
abded5c7a4b718e35ac4eb4d8486c01b850c5e9931bd62aba0499405875fc4e1  lufox/logo-dark.svg
bb14fee82adb185aa7f28d18197548543f718b813cfc27e891cc9cfbe8908f15  lufox/logo.svg
```

To update, download the newer package versions, verify their integrity, copy the same two files and both licences, and update this table.
