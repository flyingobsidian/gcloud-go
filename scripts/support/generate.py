#!/usr/bin/env python3
"""Generates support.md: gcloud-go's support for gcloud-python's GA commands.

It compares gcloud-python's static completion tree
(<sdk>/data/cli/gcloud_completions.py) with gcloud-go's command tree, which
TestSupportTreeDump (internal/cli/support_tree_test.go) writes, and lists for
every GA command whether gcloud-go implements it, has a stub, or lacks it, and
which of its flags gcloud-go supports.

Usage: scripts/support/generate.py [--sdk DIR] [--out support.md]
"""

import argparse
import ast
import datetime
import json
import os
import subprocess
import sys
import tempfile
from collections import defaultdict

TRACKS = ("alpha", "beta", "preview")
REPO = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
DEFAULT_SDK = os.path.expanduser(
    "~/src/github.com/flyingobsidian/gcloud-go/reference/google-cloud-sdk-596.0.2")


def load_python(sdk):
    src = open(os.path.join(sdk, "data", "cli", "gcloud_completions.py")).read()
    tree = ast.literal_eval(src[src.index("{"):])
    ga, other = {}, set()

    def walk(node, path, track):
        for name, sub in (node.get("commands") or {}).items():
            if not path and track == "ga" and name in TRACKS:
                walk(sub, [], name)
                continue
            p = path + [name]
            key = " ".join(p)
            if track == "ga":
                ga[key] = {"flags": sorted(sub.get("flags") or {}), "group": bool(sub.get("commands"))}
            else:
                other.add(key)
            walk(sub, p, track)

    walk(tree, [], "ga")
    return sorted(tree.get("flags") or {}), ga, other


def load_go():
    with tempfile.TemporaryDirectory() as tmp:
        out = os.path.join(tmp, "go_tree.json")
        # Like the Makefile: limit go to half the CPUs and half the memory.
        cpus = max(1, (os.cpu_count() or 2) // 2)
        mem = os.sysconf("SC_PAGE_SIZE") * os.sysconf("SC_PHYS_PAGES") // 2
        cmd = ["systemd-run", "--user", "--scope", "--quiet", "-p", "CPUQuota=%d%%" % (cpus * 100),
               "-p", "MemoryMax=%d" % mem, "-p", "MemorySwapMax=0",
               "env", "GCLOUD_GO_SUPPORT_TREE=" + out, "GOMAXPROCS=%d" % cpus,
               "GOMEMLIMIT=%d" % mem, "GOFLAGS=-p=%d" % cpus,
               "go", "test", "./internal/cli/", "-run", "^TestSupportTreeDump$", "-count=1"]
        subprocess.run(cmd, cwd=REPO, check=True, stdout=subprocess.DEVNULL)
        return json.load(open(out))


def flags(fs):
    return ", ".join("`%s`" % f for f in fs) if fs else ""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--sdk", default=DEFAULT_SDK)
    ap.add_argument("--out", default=os.path.join(REPO, "support.md"))
    args = ap.parse_args()

    version = os.path.basename(os.path.normpath(args.sdk)).replace("google-cloud-sdk-", "")
    py_globals, py, py_other = load_python(args.sdk)
    go = load_go()
    go_globals, go_cmds = go["globals"], go["commands"]

    rows = defaultdict(list)
    counts = defaultdict(lambda: defaultdict(int))
    for path, info in sorted(py.items()):
        if info["group"]:
            continue
        top = path.split(" ")[0]
        g = go_cmds.get(path)
        pyf = [f for f in info["flags"] if f not in py_globals]
        if g is None or g["group"]:
            status = "missing"
        elif g["stub"]:
            status = "stub"
        else:
            status = None
        row = {"path": path, "supported": [], "missing": [], "extra": []}
        if status is None:
            have = set(g["flags"]) | set(go_globals)
            row["supported"] = [f for f in pyf if f in have]
            row["missing"] = [f for f in pyf if f not in have]
            row["extra"] = sorted(set(g["flags"]) - set(info["flags"]) - set(go_globals))
            status = "partial" if row["missing"] else "full"
        row["status"] = status
        rows[top].append(row)
        counts[top][status] += 1
        counts[top]["total"] += 1

    go_only = []
    for path, g in sorted(go_cmds.items()):
        if g["group"] or g["stub"] or path in py or path.split(" ")[0] in TRACKS:
            continue
        go_only.append((path, "alpha/beta/preview only in gcloud-python" if path in py_other
                        else "hidden in gcloud-python, or a gcloud-go addition"))

    tot = defaultdict(int)
    for c in counts.values():
        for k, v in c.items():
            tot[k] += v
    label = {"full": "Full", "partial": "Partial", "stub": "Stub", "missing": "Missing"}

    w = []
    w.append("# gcloud-go Command Support\n")
    w.append("How gcloud-go supports the GA commands and flags of gcloud-python %s. "
             "Generated on %s by `scripts/support/generate.py` from gcloud-python's static "
             "completion tree (`data/cli/gcloud_completions.py`) and gcloud-go's command tree "
             "(`TestSupportTreeDump`); regenerate it after changing commands.\n"
             % (version, datetime.date.today().isoformat()))
    w.append("Status of each command:\n")
    w.append("- **Full**: implemented, with every gcloud-python flag.")
    w.append("- **Partial**: implemented, but some gcloud-python flags are missing. Many such "
             "commands take the request body from a file instead (`--config-file`, "
             "`--config-from-file`, `--source`, ...), listed under gcloud-go-only flags.")
    w.append("- **Stub**: registered, but fails with \"not yet implemented\".")
    w.append("- **Missing**: not registered.\n")
    w.append("Only names are compared: positional arguments, flag values and behaviour are not. "
             "The completion tree omits hidden commands and flags, and alpha, beta and preview "
             "commands are not listed (gcloud-go follows the GA track).\n")

    w.append("## Summary\n")
    w.append("| | Commands |\n|---|---|")
    pct = 100.0 * (tot["full"] + tot["partial"]) / max(1, tot["total"])
    w.append("| gcloud-python GA commands | %d |" % tot["total"])
    w.append("| Full | %d |" % tot["full"])
    w.append("| Partial | %d |" % tot["partial"])
    w.append("| Stub | %d |" % tot["stub"])
    w.append("| Missing | %d |" % tot["missing"])
    w.append("| Implemented (Full + Partial) | %.1f%% |" % pct)
    w.append("| gcloud-go-only commands | %d |\n" % len(go_only))

    w.append("## Global flags\n")
    w.append("`--version` is a root flag in both (`gcloud --version`).\n")
    w.append("| Flag | gcloud-python | gcloud-go |\n|---|---|---|")
    for f in sorted(set(py_globals) | set(go_globals)):
        inpy = f in py_globals
        # cobra adds --help to every command, and --version to the root, rather
        # than as persistent flags.
        ingo = f in go_globals or f == "--help" or f in go.get("rootFlags", [])
        w.append("| `%s` | %s | %s |" % (f, "yes" if inpy else "no", "yes" if ingo else "no"))
    w.append("")

    w.append("## Command groups\n")
    w.append("| Group | Commands | Full | Partial | Stub | Missing |\n|---|---|---|---|---|---|")
    for top in sorted(counts):
        c = counts[top]
        anchor = "gcloud-" + top
        w.append("| [`%s`](#%s) | %d | %d | %d | %d | %d |" % (
            top, anchor, c["total"], c["full"], c["partial"], c["stub"], c["missing"]))
    w.append("")

    w.append("## Commands\n")
    w.append("Per group: the implemented commands with their flags, then the stub and missing "
             "commands. Command names are relative to the group.\n")
    for top in sorted(rows):
        w.append("### gcloud %s\n" % top)
        impl = [r for r in rows[top] if r["status"] in ("full", "partial")]
        rel = lambda r: r["path"][len(top) + 1:] or top
        if impl:
            w.append("| Command | Status | Supported flags | Missing flags | gcloud-go-only flags |")
            w.append("|---|---|---|---|---|")
            for r in impl:
                w.append("| `%s` | %s | %s | %s | %s |" % (
                    rel(r), label[r["status"]], flags(r["supported"]), flags(r["missing"]), flags(r["extra"])))
            w.append("")
        for status in ("stub", "missing"):
            names = [rel(r) for r in rows[top] if r["status"] == status]
            if names:
                w.append("**%s:** %s\n" % (label[status], ", ".join("`%s`" % n for n in names)))

    w.append("## gcloud-go-only commands\n")
    w.append("Implemented in gcloud-go but not GA commands in gcloud-python's completion tree.\n")
    w.append("| Command | In gcloud-python |\n|---|---|")
    for path, note in go_only:
        w.append("| `%s` | %s |" % (path, note))
    w.append("")

    with open(args.out, "w") as f:
        f.write("\n".join(w))
    print("%s: %d commands (%d full, %d partial, %d stub, %d missing), %d gcloud-go-only"
          % (args.out, tot["total"], tot["full"], tot["partial"], tot["stub"], tot["missing"], len(go_only)))


if __name__ == "__main__":
    sys.exit(main())
