# Troubleshooting

When something fails, a notification appears in the bottom-right corner. Its title is the error
code (e.g. `NAV-2001`). Search for that code here.

The notification has two buttons:

- **Copy details** — copies the code, message, time, version and browser. That is all a developer needs.
- **Troubleshooting** — opens this document.

---

## Check these first

1. Is the console window still open? Closing it stops the local service.
2. Chinese characters and spaces in paths are usually fine, but for permission errors try moving the program to a simple path like `D:\Naven`.
3. Antivirus software or Windows **Controlled folder access** can block the program from writing to Documents. If you see `NAV-1001`, check this first.

---

## NAV-0001 Cannot reach the local service

**Symptom**: every button shows this, the list does not refresh.

**Cause**: `naven.exe` has exited, or the port is taken.

**Fix**:
1. Check the console window — is it still running, what did it print?
2. Close every `naven.exe` process and start it again
3. If the port is busy, use another: `naven.exe --port 8788`

---

## NAV-1001 Failed to save configuration

**Symptom**: adding a folder, switching libraries or changing the theme reports a save failure.

**Cause**: `Documents\Naven` could not be created or is not writable. Naven only uses this folder and never falls back to `%AppData%` or the program folder.

**Fix**:
1. Windows Security → Virus & threat protection → Ransomware protection → Controlled folder access: allow `naven.exe`, or turn it off temporarily
2. Make sure the program folder is not read-only
3. If nothing works, move the whole program folder to `D:\Naven`
4. Config and data live in the data folder (`Documents\Naven` by default); the program folder only holds the program.

---

## NAV-1002 No usable data directory

**Fix**: check the disk is not full and that `Documents` exists and is writable. The startup error
prints the full path and system error; if it says access denied, allow `naven.exe` under Windows
Security → Virus & threat protection → Ransomware protection → Controlled folder access. There is
**no fallback directory** and no environment override.

---

## NAV-1003 Failed to save preferences

**Symptom**: theme, language or layout is not remembered.

**Fix**: same as `NAV-1001`. If it cannot be saved, everything still works — preferences just reset on restart.

---

## NAV-2001 No library selected

**Fix**: pick one in the dropdown at the top, or click **Add folder**.

---

## NAV-2002 Library not found

**Cause**: the folder was moved, renamed or deleted.

**Fix**: add it again at the new location. Old history stays in the database but is no longer shown.

---

## NAV-2003 / NAV-2005 Folder missing or unreadable

**Fix**:
1. Check the path spelling — copy it straight from Explorer's address bar
2. Network drives and external disks may be disconnected
3. Do not pick folders that need administrator rights

---

## NAV-2004 No .ogg files in this folder

**Cause**: you selected the parent folder; the `.ogg` files are one level down.

**Fix**: keep clicking into subfolders until the hint says "N .ogg files".

---

## NAV-3001 Subtitle table unreadable

**Fix**: open **Adjust** on the subtitle card and try, in order:
1. Encoding: `UTF-8` → `GBK` → `UTF-16 LE`
2. Delimiter: comma / semicolon / tab / pipe
3. Reading mode: standard CSV / line split / first-last

Once the lines appear, the setting is remembered.

---

## NAV-3002 Nothing to write back

**Cause**: no line was edited, or it was changed back to the original.

**Fix**: edit a line first; the card then shows "N unsaved changes" and the sync button works.

---

## NAV-3003 Backup not found

**Cause**: files under `data folder\work\backups\<library>\csv` were deleted.

**Fix**: without the backup there is nothing to restore. Avoid cleaning the `work` folder inside the data folder by hand.

---

## NAV-3004 / NAV-3005 / NAV-3006 / NAV-3007 Write-back failures

**Cause**: planning, backing up or writing the file failed — usually the file is locked.

**Fix**:
1. Close Excel or Notepad if the CSV is open there
2. Make sure the CSV is not read-only
3. Refresh the page and retry

---

## NAV-4001 File missing

**Cause**: a file in the list no longer exists on disk.

**Fix**: refresh the page (F5) to rescan.

---

## NAV-4002 Material missing

**Cause**: a file in the material pool was deleted but the page still references it.

**Fix**: drag the `.ogg` in again.

---

## NAV-4003 Write failed

**Cause**: the target file is locked (being played) or not writable.

**Fix**: close the game and any audio player, then retry. Files already replaced are not rolled back.

---

## NAV-4004 assets/blank.ogg is missing

**Cause**: the `assets` folder next to the program was deleted. Blank mode needs that silent file.

**Fix**: unpack the release zip again and restore `assets`.

---

## NAV-4005 Illegal path

**Cause**: a request tried to escape the library folder.

**Fix**: normal use never triggers this. Refresh the page and retry.

---

## NAV-5001 / NAV-5004 The uploaded file is not Ogg

**Fix**: only Ogg Vorbis is supported. Convert `.wav`, `.mp3` or a renamed fake `.ogg` with a
format converter and drag it in again.

---

## NAV-5002 / NAV-5003 Upload read or save failed

**Fix**: check the file is intact, `data folder\work\uploads` is writable and the disk is not full.

---

## NAV-6001 / NAV-6002 / NAV-6003 Failed to save subtitle edits

**Cause**: writing to the database failed — usually `data folder\work\app.db` is locked.

**Fix**: close anything holding that file, restart the program.

---

## NAV-7001 / NAV-7002 / NAV-7003 History failures

**Fix**: same as `NAV-6001` — check `data folder\work\app.db` and free disk space.

---

## NAV-8001 repak.exe not found

**Symptom**: clicking **Export .pak** says the packer is missing.

**Cause**: the `tools` folder from the release was deleted, or a self-built copy has no `repak.exe`.

**Fix**: unpack the release zip again and put `tools` back next to the program. The expected path is
`<program>\tools\repak.exe`.

---

## NAV-8002 Pack staging failed

**Symptom**: export fails right away while creating the staging folder or copying files.

**Cause**: `data folder\work\pack` is not writable, or the disk is full. Packing first copies the selected audio
into `data folder\work\pack`, so it needs roughly as much free space as the library itself.

**Fix**:
1. Check free disk space
2. Make sure `work` inside the data folder is not read-only
3. Add `naven.exe` to the antivirus allow list

---

## NAV-8003 repak failed

**Symptom**: export ends with a packing failure.

**Cause**: `repak.exe` could not start or was blocked. The **details** in the notification contain the
last lines of repak's output.

**Fix**:
1. Run `tools\repak.exe` in a terminal; if it prints help, the binary itself is fine
2. An antivirus may block it as an unknown program — allow it and retry
3. Packing 30k+ files keeps the disk busy; avoid other heavy work meanwhile

---

## NAV-8004 repak produced no file

**Symptom**: repak reported success but `data folder\work\paks` has no pak, or the rename failed.

**Fix**: check the repak output in **details**; make sure `data folder\work\paks` is writable and no same-named file
is locked. Restart the program and retry.

---

## NAV-8005 Nothing to pack

**Symptom**: export is rejected.

**Cause**: by default only changed files are packed, and nothing has been replaced yet; or the library
folder holds no `.ogg`.

**Fix**: replace a batch first, or tick **Whole library**.

---

## NAV-8006 No usable characters in the name

**Cause**: the name only contains characters that are illegal in file names
(`\ / : * ? " < > |`).

**Fix**: use letters, digits and underscores, e.g. `SWATA_01_Fix`.

---

## NAV-8007 pak file not found

**Symptom**: **Unpack** says the file is missing, or that only `.pak` is supported.

**Cause**: wrong path, moved file, or a zip / rar was picked.

**Fix**: select the file in Explorer, copy the full path from the address bar and paste it in; only
`.pak` files can be unpacked.

---

## NAV-8008 Unpack failed

**Symptom**: unpacking fails partway.

**Cause**: a damaged pak, a pak locked by the game, or an encrypted pak (these cannot be unpacked).

**Fix**:
1. Close the game and retry
2. Try another pak to see whether the file itself is the problem
3. **Details** holds the last lines of repak output — attach them when reporting

A half-written output folder is cleaned up automatically.

---

## NAV-9001 ~ NAV-9004 Request rejected

These mean: malformed request, confirmation required, nothing to do, unknown action. Normal use
does not hit them; usually the page and the program are out of sync.

**Fix**: close the window and open it again so both reload.

---

## NAV-9501 Update check failed

**Symptom**: the update dialog says GitHub is unreachable, rate-limited, or returned something odd.

**Cause**: github.com / api.github.com is unstable from your network, or the proxy does not work.

**Fix**:
1. Enter a proxy such as `http://127.0.0.1:7890` in the dialog and click **Retry with proxy**
2. If Clash or similar already enabled the system proxy, plain **Retry with proxy** uses it
3. Otherwise click **Open in browser**, download the zip from Releases, and replace the program
   folder by hand; the data folder does not need to be touched
4. Fully offline: start with `--no-update` or set `NAVEN_NO_UPDATE=1`

---

## NAV-9502 Update download failed

**Symptom**: progress stops halfway, or the download never starts.

**Cause**: network drop, unstable proxy, or not enough disk space.

**Fix**: cancel and retry; check free disk space; if it keeps failing, download from Releases manually.

---

## NAV-9503 Update package checksum failed

**Symptom**: the download completes but is rejected and discarded.

**Cause**: the file was corrupted in transit, or the release has no SHA-256.

**Fix**: download again. If it keeps failing, download the zip manually and compare the checksum
shown on the release page.

---

## NAV-9504 Invalid update package

**Symptom**: the package is incomplete, the version does not match, or it contains unsafe paths.

**Cause**: the release zip is malformed (missing `naven.exe` or `web/index.html`, or `version.json`
does not match the tag).

**Fix**: download the latest zip from Releases manually. If that also fails, the release itself is
broken — wait for a fix.

---

## NAV-9505 Update install failed

**Symptom**: on launch Naven reports that files could not be replaced and keeps running the old version.

**Cause**: antivirus or Controlled Folder Access is holding the files, or the disk is full.

**Fix**:
1. Allow the program folder in your antivirus
2. Close any Explorer window showing the program folder, then start again
3. Make sure there is free disk space
4. As a last resort, unzip the release over the program folder by hand (the data folder is separate)

Old files stay next to the new ones as `*.old-<version>`; delete them once the new version works.

---

## NAV-9506 Auto-update not supported here

**Symptom**: **Install on next launch** is refused.

**Cause**: `naven.exe` is not in the program folder (for example a `dist/` or dev build), so
self-replacement would modify the wrong place.

**Fix**: put the whole release folder in a normal folder and run the `naven.exe` inside it, or
replace files manually.

---

## NAV-9999 Unclassified internal error

**Fix**: restart the program once. If it keeps happening, click **Copy details** and send that text.

---

## When reporting a problem

Click **Copy details** on the notification. It looks like this:

```
[Naven error report]
code: NAV-1001
message: Failed to save configuration
hint: ...
detail: Access is denied.
time: 2026-12-07 22:41:03
version: 0.1.0
url: http://127.0.0.1:8777/
browser: ...
```

That is usually enough to locate the problem.
