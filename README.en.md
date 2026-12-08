# Naven

A small tool for replacing voice lines in Ready or Not.

It started with a concrete goal: swap the SWAT radio callouts for another character's voice.
One voice folder holds about 2,700 `.ogg` files spread over 500-odd "families"
(`ArrestingCivilian_0..12` is one family), plus a Chinese/English subtitle table.
Replacing them by hand is not realistic, so this exists.

What it does: scans a folder, groups files by family, lets you pick which ones to replace,
drag in your own audio, overwrites the files, keeps backups, and can roll back.
It also reads and writes the subtitle table.

Runs locally and uploads nothing. The only network access is the optional update check,
which reads public GitHub Release metadata and sends no local data.

[中文说明](README.md)

## Usage

1. Run `naven.exe`; the browser opens automatically
2. Click **Add folder** and pick the folder that contains the `.ogg` files
3. Tick the files you want to replace; **Select all** on a family row takes the whole set
4. Drop `.ogg` files into the material panel; their order is the assignment order
5. Pick a mode, click **Replace & write**, confirm

The first launch walks through a full-screen tour. It does not show again once finished, and
**Replay the tour** in Help brings it back.

Replacement **overwrites the source files** — no copies. Before the first replacement of a
file its original audio is backed up to `Documents\Naven\work\backups\<library>\audio\`, and the
whole batch can be reverted from the history panel.

## Modes

A mode is not a standalone switch. It is a summary of what the current selection should do:

| Mode | Meaning |
| --- | --- |
| Replace all | every selected file gets a material |
| Blank all | every selected file becomes silent |
| Keep all | selected files are left alone |
| Custom | the selection contains different actions |

Clicking a mode applies it to everything selected. Changing a single row switches the mode
back to Custom. Nothing outside the selection is touched.

Materials are assigned round-robin when there are fewer of them than files.

## Subtitle tables

The tool looks for `sub_zh.csv` and `sub_en.csv` next to the audio. Different names can be
set under **Adjust**.

Encoding: UTF-8 (with or without BOM), GBK, UTF-16. Delimiter: comma, semicolon, tab, pipe.
Header presence and column mapping are configurable. It also reports anomalies while reading —
unbalanced quotes, duplicate keys, rows with the wrong number of columns.

Editing: click a Chinese or English line, press Enter to save. Edits are kept locally until
you press **Sync to CSV**. That shows a preview of every line it would change, then backs up
the file and writes it atomically.

## Exporting a .pak

Once the audio is replaced and the subtitles are synced, click **Export .pak** in the side panel.
The result lands in `Documents\Naven\work\paks\`:

```
pakchunk999-<the name you type>.pak
```

- Only **changed** files are packed by default (replaced or blanked); tick **Whole library** to pack everything
- **Include subtitles** puts `sub_zh.csv` / `sub_en.csv` into the same pak folder as the audio. This is
  provisional: it assumes the tables sit next to the audio. Turn it off if unsure
  path hash seed `0`
- Packing runs `tools\repak.exe` from the program folder
- Repak Repo: https://github.com/trumank/repak, thanks to `trumank`

Paths inside the pak are `ReadyOrNot/Content/VO_PC/<folder>/<file>.ogg`, where `<folder>` is the
library folder name (e.g. `SWATA_01`). Install instructions (where to drop the pak, whether to ship a
readme) are not written yet.

**Unpack .pak** does one thing: unpacks a pak back into a folder. It lands next to the pak in a
same-named folder, adding a `-unpacked` suffix when that exists; existing files are never
overwritten and nothing is imported into the library.

## Update check

The version button (`v0.2.0`) in the header opens it; a small dot appears when a newer release exists.

- Checks automatically on launch (can be turned off in the dialog) and downloads in the background
- Click **Install on next launch**; files are replaced the **next time you start Naven**
- Only `naven.exe`, `web/`, `assets/`, `docs/` and `tools/` are replaced; the data folder
  (`Documents\Naven` by default) is untouched
- Packages are verified with SHA-256; a bad package is refused and a failed install rolls back

GitHub is often unreachable from mainland China. Enter a proxy (e.g. `http://127.0.0.1:7890`)
in the update dialog and click **Retry with proxy**; if a system proxy is enabled (Clash etc.),
plain retry already uses it. Otherwise download the zip from the Releases page and replace by hand.

For fully offline machines, start with `--no-update` or set `NAVEN_NO_UPDATE=1`.

## Where files live

**The program folder only holds the program itself.** Databases, backups and caches live in
Documents, so replacing or deleting the program never loses them.

| What | Where |
| --- | --- |
| Program | `naven.exe`, `web/`, `assets/`, `docs/`, `tools/` |
| Settings (libraries, theme, layout, language, updates) | `Documents\Naven\config.json`, `prefs.json` |
| Database, cache, uploads, backups, manifests, exported paks | `Documents\Naven\work\` |

The data folder is always `Documents\Naven` and is created automatically when missing
(including `Documents`). Naven does not fall back to `%AppData%`, the program folder or anywhere
else. If creation fails, startup prints the full path and the system error; the usual cause is
Windows Security's "Controlled folder access" blocking `naven.exe` — allow it there.

## Status

`0.2.0`. Adds update checks and install-on-next-launch, the Documents data folder, and the
full-screen onboarding tour. Rows marked × are later work.

| Capability | Status | Notes |
| --- | --- | --- |
| Folder scan and grouping | ✔ | 2,737 files in about 2.7 s |
| Material pool | ✔ | drag to reorder, preview |
| Batch replacement | ✔ | overwrite, first-time backup |
| History and revert | ✔ | per batch, verified byte-for-byte |
| Subtitle reading | ✔ | encoding / delimiter / strategy autodetect |
| Subtitle editing and write-back | ✔ | preview, backup, atomic write |
| Pak export | ✔ | changed files by default, whole library optional |
| Three layouts | ✔ | classic / three-column / bottom dock |
| Light and dark theme | ✔ | circular reveal transition |
| Chinese and English UI | ✔ | help docs too |
| Onboarding tour | ✔ | full screen on first launch, replay from Help |
| Error codes and help | ✔ | NAV-xxxx, copyable report |
| Update check | ✔ | auto check/download, install on next launch, opt-out |

## When something breaks

A notification appears in the bottom-right corner. Its title is the error code. It shows a
likely cause, a copy button, and a link to the docs. The `?` button in the header opens the
same docs, with a search box that takes error codes or keywords.

## Building from source

Go 1.23+ and Node 20+.

```bash
cd apps/web && npm install     # once
cd ../..
node scripts/build.mjs
```

Output:

```
dist/naven.exe
dist/web/          frontend
dist/assets/       blank.ogg
dist/docs/         help docs
dist/tools/        repak.exe and friends
dist/version.json  version, commit, build time
release/           clean folder and zip (with a .sha256 next to the zip)
```

Runtime data goes to `Documents\Naven` (created automatically when missing); `dist/` no longer
gets a `work` folder.

Backend only:

```bash
cd apps/api && go run ./cmd/naven --port 8777 --no-browser
```

## Layout

```
apps/api/           Go backend
  cmd/naven/        entry point
  internal/audio/   audio metadata and index
  internal/dialogue/subtitle parsing and writing
  internal/store/   SQLite
  internal/server/  HTTP API
  internal/update/  update check and self-update
  internal/apperr/  error codes
apps/web/           Vue 3 + Naive UI
assets/             blank.ogg
docs/               help docs
tools/              repak.exe (used for pak export)
scripts/            build scripts
```

## Notes

- Only `.ogg` (Ogg Vorbis); convert other formats first
- One voice folder at a time, no cross-library batch
- Please do not commit game audio or extracted subtitle tables
