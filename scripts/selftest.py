#!/usr/bin/env python
"""对着运行中的服务跑一遍完整流程，验证替换、备份、历史与还原。

    python scripts/selftest.py [--base http://127.0.0.1:8777] [--audio <含 ogg 的目录>]

会在仓库下建 .runtime/selftest/ 作为临时库，跑完删掉。
"""
from __future__ import annotations

import argparse
import hashlib
import json
import shutil
import sys
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
fails: list[str] = []


def check(cond, msg):
    print(("  ok   " if cond else "  FAIL ") + msg)
    if not cond:
        fails.append(msg)


class Client:
    def __init__(self, base: str):
        self.base = base.rstrip("/")

    def get(self, path: str):
        with urllib.request.urlopen(self.base + path, timeout=120) as r:
            return json.loads(r.read().decode("utf-8"))

    def post(self, path: str, payload=None, raw: bytes | None = None, headers=None):
        if raw is not None:
            data, hdrs = raw, (headers or {})
        else:
            data = json.dumps(payload or {}).encode()
            hdrs = {"Content-Type": "application/json"}
        req = urllib.request.Request(self.base + path, data=data, method="POST", headers=hdrs)
        try:
            with urllib.request.urlopen(req, timeout=180) as r:
                return r.status, json.loads(r.read().decode("utf-8"))
        except urllib.error.HTTPError as e:
            return e.code, json.loads(e.read().decode("utf-8"))


def md5(p: Path) -> str:
    return hashlib.md5(p.read_bytes()).hexdigest()


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", default="http://127.0.0.1:8777")
    ap.add_argument("--audio", default="", help="提供 ogg 样例的目录")
    args = ap.parse_args()

    cli = Client(args.base)
    donor_dir = Path(args.audio) if args.audio else None
    if donor_dir is None:
        for cand in (ROOT.parent / "SWATA_01", ROOT / "testdata"):
            if cand.is_dir() and any(cand.glob("*.ogg")):
                donor_dir = cand
                break
    if donor_dir is None:
        print("找不到可用的 ogg 样例，用 --audio 指定")
        return 1

    work = ROOT / ".runtime" / "selftest"
    lib_dir = work / "SWATX"
    shutil.rmtree(work, ignore_errors=True)
    lib_dir.mkdir(parents=True)

    donors = sorted(donor_dir.glob("*.ogg"))[:2]
    for i, d in enumerate(donors):
        shutil.copyfile(d, lib_dir / f"[CALL]TestFam_{i}.ogg")
    zh = "Key,Dialogue,Context\r\n[CALL]TestFam_0,一,\r\n[CALL]TestFam_1,二,\r\n"
    (lib_dir / "sub_zh.csv").write_bytes(b"\xef\xbb\xbf" + zh.encode("utf-8"))
    before = {p.name: md5(p) for p in lib_dir.glob("*.ogg")}

    print("[1] 添加素材库")
    code, res = cli.post("/api/lib/add", {"path": str(lib_dir)})
    check(code == 200, f"添加目录（{res.get('error', 'ok')}）")
    lib = res.get("lib", {})
    check(lib.get("id") == "swatx", f"库 id = {lib.get('id')}")

    data = cli.get("/api/data")
    check(data["totals"]["files"] == 2, f"2 个文件（{data['totals']['files']}）")

    print("[2] 上传素材并替换")
    up = cli.post("/api/upload", raw=donors[0].read_bytes(),
                  headers={"X-Filename": urllib.parse.quote("A.ogg")})
    check(up[0] == 200, "上传成功")
    mats = {u["name"]: u["id"] for u in up[1]["items"]}

    code, res = cli.post("/api/build", {"mode": "partial", "confirm": True, "entries": [
        {"key": "[CALL]TestFam_0", "action": "material", "material": mats["A.ogg"]},
        {"key": "[CALL]TestFam_1", "action": "blank"},
    ]})
    check(code == 200, f"替换成功（{res.get('error')}）")
    check(res.get("replaced") == 2, f"替换 2 个（{res.get('replaced')}）")
    check(md5(lib_dir / "[CALL]TestFam_0.ogg") == md5(donors[0]), "源文件 0 == 素材 A")
    check((lib_dir / "[CALL]TestFam_1.ogg").read_bytes() != b"", "源文件 1 已被写入")

    bak_dir = ROOT / "work" / "backups" / lib["id"] / "audio"
    check(bak_dir.is_dir() and len(list(bak_dir.glob("*.bak-*"))) == 2, "原始音频已备份")

    print("[3] 历史与标记")
    data = cli.get("/api/data")
    check(data["totals"]["done"] == 2, f"已处理 2（{data['totals']['done']}）")
    check(data["history"]["count"] == 1, "历史 1 批")
    slot = data["families"][0]["slots"][0]
    check(slot.get("mark") and slot["mark"]["action"] in ("material", "blank"), "槽位有标记")

    print("[4] 还原")
    build_id = data["history"]["builds"][0]["id"]
    code, res = cli.post("/api/history/delete", {"id": build_id, "restore": True})
    check(code == 200 and res.get("restored") == 2, f"还原 2 个（{res.get('restored')}）")
    after = {p.name: md5(p) for p in lib_dir.glob("*.ogg")}
    check(after == before, "源文件逐字节回到原始状态")
    check(cli.get("/api/data")["totals"]["done"] == 0, "标记清空")

    print("[5] 台词改动与写回")
    csv_path = lib_dir / "sub_zh.csv"
    csv_before = csv_path.read_bytes()

    code, res = cli.post("/api/edit/set", {"key": "[CALL]TestFam_0", "field": "zh", "text": "改过的中文"})
    check(code == 200, f"保存改动（{res.get('error')}）")
    data = cli.get("/api/data")
    slot0 = data["families"][0]["slots"][0]
    check(slot0["zh"] == "改过的中文" and slot0.get("zhEdited"), "接口读到新值且带已改标记")
    check(data["editStats"]["total"] == 1, f"未同步改动 1 处（{data['editStats']['total']}）")

    code, res = cli.post("/api/csv/writeback", {"which": "zh", "dryRun": True})
    check(code == 200 and res["linesChanged"] == 1, f"预演只改 1 行（{res.get('linesChanged')}）")
    check(csv_path.read_bytes() == csv_before, "预演没有写文件")

    code, res = cli.post("/api/csv/writeback", {"which": "zh"})
    check(code == 200 and res.get("written") == 1, f"写回 1 处（{res.get('error')}）")
    after_csv = csv_path.read_bytes()
    check(after_csv != csv_before, "文件已更新")
    check(after_csv.startswith(b"\xef\xbb\xbf"), "BOM 保留")
    check(cli.get("/api/data")["editStats"]["total"] == 0, "覆盖层已清空")

    code, res = cli.post("/api/csv/restore", {"which": "zh", "backup": res["backup"]})
    check(code == 200, f"恢复备份（{res.get('error')}）")
    check(csv_path.read_bytes() == csv_before, "逐字节回到写回前")

    print("[6] 清理")
    for u in cli.get("/api/state")["uploads"]:
        cli.post("/api/upload/delete", {"id": u["id"]})
    cli.post("/api/lib/remove", {"id": lib["id"], "purge": True})
    shutil.rmtree(work, ignore_errors=True)
    shutil.rmtree(ROOT / "work" / "backups", ignore_errors=True)
    check(all(l["id"] != lib["id"] for l in cli.get("/api/state")["libs"]), "测试库已移除")

    print("\n全部通过" if not fails else f"\n失败 {len(fails)} 项")
    return 0 if not fails else 1


if __name__ == "__main__":
    sys.exit(main())
