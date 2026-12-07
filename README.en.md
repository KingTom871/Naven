# Naven

A small tool for replacing voice lines in Ready or Not.

It started with a concrete goal: swap the SWAT radio callouts for another character's voice.
One voice folder holds about 2,700 `.ogg` files spread over 500-odd "families"
(`ArrestingCivilian_0..12` is one family), plus a Chinese/English subtitle table.
Replacing them by hand is not realistic, so this exists.

What it does: scans a folder, groups files by family, lets you pick which ones to replace,
drag in your own audio, overwrites the files, keeps backups, and can roll back.
It also reads and writes the subtitle table.

Runs locally only. No network, nothing uploaded.

[中文说明](README.md)

## Usage

1. Run `naven.exe`; the browser opens automatically
2. Click **Add folder** and pick the folder that contains the `.ogg` files
3. Tick the files you want to replace; **Select all** on a family row takes the whole set
4. Drop `.ogg` files into the material panel; their order is the assignment order
5. Pick a mode, click **Replace & write**, confirm

Replacement **overwrites the source files** — no copies. Before the first replacement of a
file its original audio is backed up to `<program>\work\backups\<library>\audio\`, and the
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

## Where files live

| What | Where |
| --- | --- |
| Program | `naven.exe` |
| Frontend | `web/` |
| Silent clip | `assets/blank.ogg` |
| Help docs | `docs/` |
| Settings (libraries, theme, layout, language) | `Documents\Naven\` |
| Database, cache, uploads, backups | `<program>\work\` |

If the settings folder is not writable — antivirus "controlled folder access" often causes
this — it falls back to `<program>\work\config`, then `%AppData%\Naven`, then
`%LocalAppData%\Naven`.

## Status

`0.1.0`, first usable release. The two × rows are later work.

| Capability | Status | Notes |
| --- | --- | --- |
| Folder scan and grouping | ✔ | 2,737 files in about 2.7 s |
| Material pool | ✔ | drag to reorder, preview |
| Batch replacement | ✔ | overwrite, first-time backup |
| History and revert | ✔ | per batch, verified byte-for-byte |
| Subtitle reading | ✔ | encoding / delimiter / strategy autodetect |
| Subtitle editing and write-back | ✔ | preview, backup, atomic write |
| Three layouts | ✔ | classic / three-column / bottom dock |
| Light and dark theme | ✔ | circular reveal transition |
| Chinese and English UI | ✔ | help docs too |
| Error codes and help | ✔ | NAV-xxxx, copyable report |
| Pak export | × | planned 0.2 |
| Update check | × | planned 0.3 |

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
release/           clean folder and zip, only the above
```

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
  internal/apperr/  error codes
apps/web/           Vue 3 + Naive UI
assets/             blank.ogg
docs/               help docs
scripts/            build scripts
```

## Notes

- Only `.ogg` (Ogg Vorbis); convert other formats first
- One voice folder at a time, no cross-library batch
- Please do not commit game audio or extracted subtitle tables
