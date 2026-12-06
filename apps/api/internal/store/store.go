// Package store 管理本地 SQLite：处理历史、文件状态、台词改动、音频备份索引。
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Build struct {
	ID       int64          `json:"id"`
	TS       string         `json:"ts"`
	Mode     string         `json:"mode"`
	Total    int            `json:"total"`
	Counts   map[string]int `json:"counts"`
	Manifest string         `json:"manifest"`
	Elapsed  float64        `json:"elapsed"`
	Items    int            `json:"items"`
}

type Mark struct {
	Action   string `json:"action"`
	Material string `json:"material"`
	Build    int64  `json:"build"`
	TS       string `json:"ts"`
}

type Item struct {
	Key      string
	Action   string
	Material string
	Bytes    int64
}

const schema = `
PRAGMA journal_mode=WAL;
PRAGMA synchronous=NORMAL;

CREATE TABLE IF NOT EXISTS builds (
  id        INTEGER PRIMARY KEY AUTOINCREMENT,
  lib_id    TEXT NOT NULL,
  ts        TEXT NOT NULL,
  mode      TEXT,
  total     INTEGER NOT NULL DEFAULT 0,
  counts    TEXT NOT NULL DEFAULT '{}',
  manifest  TEXT,
  elapsed   REAL
);
CREATE INDEX IF NOT EXISTS idx_builds_lib ON builds(lib_id, id DESC);

CREATE TABLE IF NOT EXISTS build_items (
  build_id  INTEGER NOT NULL,
  lib_id    TEXT NOT NULL,
  key       TEXT NOT NULL,
  action    TEXT NOT NULL,
  material  TEXT,
  bytes     INTEGER,
  PRIMARY KEY (build_id, key)
);
CREATE INDEX IF NOT EXISTS idx_items_lib_key ON build_items(lib_id, key);

CREATE TABLE IF NOT EXISTS marks (
  lib_id    TEXT NOT NULL,
  key       TEXT NOT NULL,
  action    TEXT NOT NULL,
  material  TEXT,
  build_id  INTEGER,
  ts        TEXT,
  PRIMARY KEY (lib_id, key)
);

CREATE TABLE IF NOT EXISTS edits (
  lib_id    TEXT NOT NULL,
  key       TEXT NOT NULL,
  field     TEXT NOT NULL,
  text      TEXT NOT NULL,
  at        TEXT,
  PRIMARY KEY (lib_id, key, field)
);

CREATE TABLE IF NOT EXISTS audio_backups (
  lib_id    TEXT NOT NULL,
  key       TEXT NOT NULL,
  path      TEXT NOT NULL,
  bytes     INTEGER,
  ts        TEXT,
  PRIMARY KEY (lib_id, key)
);
`

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("初始化数据库: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// ---------------------------------------------------------------- 历史

func now() string { return time.Now().Format("2006-01-02 15:04:05") }

// AddBuild 记录一批处理，并更新每个文件的最新状态。
func (s *Store) AddBuild(libID, mode string, counts map[string]int, total int,
	manifest string, items []Item, elapsed float64) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	raw, _ := json.Marshal(counts)
	res, err := tx.Exec(
		`INSERT INTO builds(lib_id, ts, mode, total, counts, manifest, elapsed) VALUES (?,?,?,?,?,?,?)`,
		libID, now(), mode, total, string(raw), manifest, elapsed)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()

	ts := now()
	for _, it := range items {
		if _, err := tx.Exec(
			`INSERT INTO build_items(build_id, lib_id, key, action, material, bytes) VALUES (?,?,?,?,?,?)`,
			id, libID, it.Key, it.Action, it.Material, it.Bytes); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(
			`INSERT INTO marks(lib_id, key, action, material, build_id, ts) VALUES (?,?,?,?,?,?)
			 ON CONFLICT(lib_id, key) DO UPDATE SET action=excluded.action,
			 material=excluded.material, build_id=excluded.build_id, ts=excluded.ts`,
			libID, it.Key, it.Action, it.Material, id, ts); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit()
}

func (s *Store) ListBuilds(libID string, limit int) ([]Build, error) {
	q := `SELECT b.id, b.ts, b.mode, b.total, b.counts, COALESCE(b.manifest,''), COALESCE(b.elapsed,0),
	       (SELECT COUNT(*) FROM build_items i WHERE i.build_id=b.id)
	      FROM builds b WHERE b.lib_id=? ORDER BY b.id DESC`
	args := []any{libID}
	if limit > 0 {
		q += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Build{}
	for rows.Next() {
		var b Build
		var counts string
		if err := rows.Scan(&b.ID, &b.TS, &b.Mode, &b.Total, &counts, &b.Manifest, &b.Elapsed, &b.Items); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(counts), &b.Counts)
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Store) CountBuilds(libID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM builds WHERE lib_id=?`, libID).Scan(&n)
	return n, err
}

func (s *Store) BuildItems(buildID int64) ([]Item, error) {
	rows, err := s.db.Query(
		`SELECT key, action, COALESCE(material,''), COALESCE(bytes,0) FROM build_items WHERE build_id=? ORDER BY key`,
		buildID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.Key, &it.Action, &it.Material, &it.Bytes); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// DeleteBuild 删掉一批，并把受影响文件的状态回退到上一批。
func (s *Store) DeleteBuild(libID string, buildID int64) ([]string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`SELECT key FROM build_items WHERE build_id=? AND lib_id=?`, buildID, libID)
	if err != nil {
		return nil, err
	}
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return nil, err
		}
		keys = append(keys, k)
	}
	rows.Close()
	if len(keys) == 0 {
		return nil, nil
	}

	if _, err := tx.Exec(`DELETE FROM build_items WHERE build_id=? AND lib_id=?`, buildID, libID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`DELETE FROM builds WHERE id=? AND lib_id=?`, buildID, libID); err != nil {
		return nil, err
	}
	for _, k := range keys {
		var action, material, ts string
		var prevID int64
		err := tx.QueryRow(
			`SELECT i.action, COALESCE(i.material,''), i.build_id, b.ts
			 FROM build_items i JOIN builds b ON b.id=i.build_id
			 WHERE i.lib_id=? AND i.key=? ORDER BY b.id DESC LIMIT 1`, libID, k).
			Scan(&action, &material, &prevID, &ts)
		if err == sql.ErrNoRows {
			if _, err := tx.Exec(`DELETE FROM marks WHERE lib_id=? AND key=?`, libID, k); err != nil {
				return nil, err
			}
			continue
		}
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(
			`UPDATE marks SET action=?, material=?, build_id=?, ts=? WHERE lib_id=? AND key=?`,
			action, material, prevID, ts, libID, k); err != nil {
			return nil, err
		}
	}
	return keys, tx.Commit()
}

func (s *Store) Marks(libID string) (map[string]Mark, error) {
	rows, err := s.db.Query(
		`SELECT key, action, COALESCE(material,''), COALESCE(build_id,0), COALESCE(ts,'')
		 FROM marks WHERE lib_id=?`, libID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Mark{}
	for rows.Next() {
		var key string
		var m Mark
		if err := rows.Scan(&key, &m.Action, &m.Material, &m.Build, &m.TS); err != nil {
			return nil, err
		}
		out[key] = m
	}
	return out, rows.Err()
}

func (s *Store) ClearHistory(libID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		`DELETE FROM build_items WHERE lib_id=?`,
		`DELETE FROM builds WHERE lib_id=?`,
		`DELETE FROM marks WHERE lib_id=?`,
	} {
		if _, err := tx.Exec(q, libID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---------------------------------------------------------------- 台词改动

func (s *Store) SetEdit(libID, key, field, text string) error {
	_, err := s.db.Exec(
		`INSERT INTO edits(lib_id, key, field, text, at) VALUES (?,?,?,?,?)
		 ON CONFLICT(lib_id, key, field) DO UPDATE SET text=excluded.text, at=excluded.at`,
		libID, key, field, text, now())
	return err
}

func (s *Store) DelEdit(libID, key, field string) error {
	if field == "" {
		_, err := s.db.Exec(`DELETE FROM edits WHERE lib_id=? AND key=?`, libID, key)
		return err
	}
	_, err := s.db.Exec(`DELETE FROM edits WHERE lib_id=? AND key=? AND field=?`, libID, key, field)
	return err
}

func (s *Store) Edits(libID string) (map[string]map[string]string, error) {
	rows, err := s.db.Query(`SELECT key, field, text FROM edits WHERE lib_id=?`, libID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]string{}
	for rows.Next() {
		var key, field, text string
		if err := rows.Scan(&key, &field, &text); err != nil {
			return nil, err
		}
		if out[key] == nil {
			out[key] = map[string]string{}
		}
		out[key][field] = text
	}
	return out, rows.Err()
}

func (s *Store) ClearEdits(libID string) error {
	_, err := s.db.Exec(`DELETE FROM edits WHERE lib_id=?`, libID)
	return err
}

// ---------------------------------------------------------------- 音频备份

func (s *Store) AddAudioBackup(libID, key, path string, size int64) error {
	_, err := s.db.Exec(
		`INSERT INTO audio_backups(lib_id, key, path, bytes, ts) VALUES (?,?,?,?,?)
		 ON CONFLICT(lib_id, key) DO NOTHING`, libID, key, path, size, now())
	return err
}

func (s *Store) AudioBackup(libID, key string) (string, bool) {
	var p string
	err := s.db.QueryRow(`SELECT path FROM audio_backups WHERE lib_id=? AND key=?`, libID, key).Scan(&p)
	if err != nil {
		return "", false
	}
	return p, true
}

func (s *Store) AudioBackups(libID string) (map[string]string, error) {
	rows, err := s.db.Query(`SELECT key, path FROM audio_backups WHERE lib_id=?`, libID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, p string
		if err := rows.Scan(&k, &p); err != nil {
			return nil, err
		}
		out[k] = p
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------- 清理

func (s *Store) PurgeLib(libID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, t := range []string{"build_items", "builds", "marks", "edits", "audio_backups"} {
		if _, err := tx.Exec(`DELETE FROM `+t+` WHERE lib_id=?`, libID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Stats struct {
	Builds  int `json:"builds"`
	Items   int `json:"items"`
	Marks   int `json:"marks"`
	Edits   int `json:"edits"`
	Backups int `json:"backups"`
}

func (s *Store) Stats(libID string) (Stats, error) {
	var st Stats
	rows, err := s.db.Query(
		`SELECT (SELECT COUNT(*) FROM builds WHERE lib_id=?),
		        (SELECT COUNT(*) FROM build_items WHERE lib_id=?),
		        (SELECT COUNT(*) FROM marks WHERE lib_id=?),
		        (SELECT COUNT(*) FROM edits WHERE lib_id=?),
		        (SELECT COUNT(*) FROM audio_backups WHERE lib_id=?)`,
		libID, libID, libID, libID, libID)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	if rows.Next() {
		err = rows.Scan(&st.Builds, &st.Items, &st.Marks, &st.Edits, &st.Backups)
	}
	return st, err
}
