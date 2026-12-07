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

**Cause**: the config directory is not writable. Default is `Documents\Naven`; if that fails the program falls back to `<program>\work\config`, then `%AppData%\Naven`.

**Fix**:
1. Windows Security → Virus & threat protection → Ransomware protection → Controlled folder access: allow `naven.exe`, or turn it off temporarily
2. Make sure the program folder is not read-only
3. If nothing works, move the whole program folder to `D:\Naven`

---

## NAV-1002 No usable configuration directory

**Fix**: check the disk is not full and that `Documents` exists and is writable. You can also set the
`NAVEN_CONFIG` environment variable to a writable folder before starting.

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

**Cause**: files under `work\backups\<library>\csv` were deleted.

**Fix**: without the backup there is nothing to restore. Avoid cleaning the `work` folder by hand.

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

**Fix**: check the file is intact, `work\uploads` is writable and the disk is not full.

---

## NAV-6001 / NAV-6002 / NAV-6003 Failed to save subtitle edits

**Cause**: writing to the database failed — usually `work\app.db` is locked.

**Fix**: close anything holding that file, restart the program.

---

## NAV-7001 / NAV-7002 / NAV-7003 History failures

**Fix**: same as `NAV-6001` — check `work\app.db` and free disk space.

---

## NAV-9001 ~ NAV-9004 Request rejected

These mean: malformed request, confirmation required, nothing to do, unknown action. Normal use
does not hit them; usually the page and the program are out of sync.

**Fix**: close the window and open it again so both reload.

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
