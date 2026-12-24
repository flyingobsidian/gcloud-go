#!/usr/bin/env python3
"""Compare two gcloud-python reference SDKs and draft gcloud-go sync issues.

Implements the mechanical parts of doc/update-reference-python-sdk-version.md.
Run the steps in order (see run.sh); every step reads and writes files in the
work directory, so steps can be rerun individually.

  tree        walk gcloud-go's command tree      -> go_tree.json, go_tops.json
  treediff    diff the CLI completion trees      -> treediff.json, treediff.md
  srcsummary  list changed lib/ files per group  -> src_summary.json, .md
  diffs       per-group diffs + signal counts    -> diffs/, f/, eff.json
  small       triage list for gen and review     -> src_small.md
  gen         assemble issue bodies              -> issues.json
  file        create the issues with gh          -> created.json
  show        print the filtered diff of one lib/ file (for writing notes)

Hand-written notes for gen go in <work>/notes.json (see README.md).
"""

import argparse
import ast
import json
import os
import re
import subprocess
import sys
import tempfile
import time
from collections import OrderedDict, defaultdict
from concurrent.futures import ThreadPoolExecutor

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
DOC = os.path.join(REPO, "doc", "update-reference-python-sdk-version.md")
DEFAULT_REF = os.path.expanduser("~/src/github.com/flyingobsidian/gcloud-go/reference")
TRACKS = ("alpha", "beta", "preview")

# Changed lines that carry no behaviour: track decorators, imports, comments,
# docstring quotes, blank lines.
NOISE = re.compile(
    r"""^[+-]\s*(
      @base\.(ReleaseTracks|Hidden|UniverseCompatible|DefaultUniverseOnly|Deprecate)
     |@calliope_base\.
     |base\.ReleaseTrack\.(ALPHA|BETA|GA|PREVIEW)[,)]*\s*$
     |release_tracks:|-\s*(ALPHA|BETA|GA|PREVIEW)\s*$
     |\#
     |import\s|from\s\S+\simport
     |$
     |hidden:\s*(true|false)
     |class\s\w+(Alpha|Beta|GA|Preview)\w*\(
     |\"\"\"|'''
    )""",
    re.X,
)
# Lines that look like help prose or string literals rather than code.
HELP_LINE = re.compile(
    r"""^\s*(['"]|f['"]|r['"]|help\s*=|help_text|short_help|detailed_help|'EXAMPLES'|"EXAMPLES"|'DESCRIPTION'|\$\s\{command\}|[)\],]+\s*$|\)+,?\s*$|\|\s*$|[A-Za-z`\[*(<].*[^:=(]$|\s*$)"""
)
CODE_WORD = re.compile(r"\b(def|return|if|raise|import|=\s*\w+\()\b")
FLAG = re.compile(r"""['"](--[a-z0-9][a-z0-9-]*)['"]""")
YFLAG = re.compile(r"""arg_name:\s*([a-z0-9][a-z0-9-]*)""")
FMT = re.compile(r"""(table\(|value\(|format\s*[:=]|AddFormat\(|display_info)""")
PROP = re.compile(r"""properties\.VALUES\.(\w+)\.(\w+)""")
TRACK = re.compile(r"ReleaseTrack|release_tracks|- (ALPHA|BETA|GA)\b")
SIG = re.compile(
    r"""(default\s*[=:]|choices|format\s*[=(:]|table\(|'--[a-z]|"--[a-z]|arg_name:|api_field:|properties\.VALUES|log\.(warning|status|err)|raise\s+\w|Error\(|\bdef\s|endpoint|api_version|request_id_field|async:|method:|collection:|is_positional|required[:=]|help_text|output:|response:|WaitFor|Poller)"""
)


def vkey(v):
    return tuple(int(x) for x in v.split("."))


def doc_versions():
    try:
        text = open(DOC).read()
    except OSError:
        return None, None
    old = re.search(r"`previous_version` is `([\d.]+)`", text)
    new = re.search(r"`new_version` is `([\d.]+)`", text)
    return (old.group(1) if old else None), (new.group(1) if new else None)


class Ctx:
    def __init__(self, args):
        dold, dnew = doc_versions()
        self.old = args.old or dold
        self.new = args.new or dnew
        if not (self.old and self.new):
            sys.exit("cannot determine versions: pass --old and --new")
        self.ref = args.reference or os.environ.get("SYNC_REFERENCE_DIR") or DEFAULT_REF
        self.work = args.work or os.environ.get("SYNC_WORK_DIR") or f"/tmp/sync-{self.new}"
        self.bin = args.bin or os.path.join(REPO, "bin", "gcloud-go")
        os.makedirs(self.work, exist_ok=True)
        self.areas = json.load(open(os.path.join(HERE, "areas.json")))

    def sdk(self, ver, *parts):
        return os.path.join(self.ref, f"google-cloud-sdk-{ver}", *parts)

    def lib(self, ver):
        return self.sdk(ver, "lib") + os.sep

    def path(self, *parts):
        return os.path.join(self.work, *parts)

    def load(self, name):
        return json.load(open(self.path(name)))

    def dump(self, name, obj):
        with open(self.path(name), "w") as f:
            json.dump(obj, f, indent=1)

    def go_commands(self):
        return {k.replace(" [run]", ""): set(v or []) for k, v in self.load("go_tree.json").items()}


# --- tree -----------------------------------------------------------------


def cmd_tree(ctx):
    env = dict(os.environ, CLOUDSDK_CONFIG=tempfile.mkdtemp())

    def comp(words):
        r = subprocess.run([ctx.bin, "__complete"] + words, capture_output=True, text=True,
                           env=env, stdin=subprocess.DEVNULL, check=False)
        return [ln.split("\t")[0] for ln in r.stdout.splitlines() if ln and not ln.startswith(":")]

    def visit(path):
        subs = [s for s in comp(path + [""]) if not s.startswith("-")]
        flags = sorted({f.split("=")[0] for f in comp(path + ["--"]) if f.startswith("--")})
        return path, subs, flags

    skip = {"help", "completion", "__complete", "__completeNoDesc"}
    out = {}
    with ThreadPoolExecutor(max_workers=max(1, (os.cpu_count() or 2) // 2)) as pool:
        frontier = [[]]
        while frontier:
            nxt = []
            for path, subs, flags in pool.map(visit, frontier):
                key = " ".join(path) + ("" if subs or not path else " [run]")
                out[key] = flags if path else None
                nxt += [path + [s] for s in subs if s not in skip]
            frontier = nxt
    ctx.dump("go_tree.json", out)
    ctx.dump("go_tops.json", sorted({k.split()[0] for k in out if k}))
    print(f"{len(out)} gcloud-go commands")


# --- treediff -------------------------------------------------------------


def load_completions(ctx, ver):
    src = open(ctx.sdk(ver, "data", "cli", "gcloud_completions.py")).read()
    return ast.literal_eval(src[src.index("{"):])


def walk_completions(node, path, out):
    track, p = "ga", path
    if p and p[0] in TRACKS:
        track, p = p[0], p[1:]
    if p:
        e = out.setdefault(" ".join(p), {"tracks": set(), "flags": {}, "ftracks": {}, "leaf": not node.get("commands")})
        e["tracks"].add(track)
        for f, v in (node.get("flags") or {}).items():
            e["flags"].setdefault(f, set()).update(v if isinstance(v, list) else [])
            e["ftracks"].setdefault(f, set()).add(track)
    for name, sub in (node.get("commands") or {}).items():
        walk_completions(sub, path + [name], out)


def completion_paths(ctx, ver):
    out = {}
    walk_completions(load_completions(ctx, ver), [], out)
    return out


def cmd_treediff(ctx):
    old, new = completion_paths(ctx, ctx.old), completion_paths(ctx, ctx.new)
    go = ctx.go_commands()
    res = defaultdict(list)

    def tr(tracks):
        return "/".join(sorted(tracks))

    def parent(k):
        return " ".join(k.split()[:-1])

    for k in sorted(new):
        if k in old or (parent(k) and parent(k) not in old):
            continue  # report only the highest new node
        e = new[k]
        subs = sorted(x for x in new if x.startswith(k + " "))
        desc = f"New command `gcloud {k}` [{tr(e['tracks'])}]"
        if subs:
            desc = f"New group `gcloud {k}` [{tr(e['tracks'])}] — {len(subs)} subcommands: " + ", ".join(
                s[len(k) + 1:] for s in subs if new[s]["leaf"])
        else:
            fl = sorted(f for f in e["flags"] if f.startswith("--"))
            if fl:
                desc += " — flags: " + ", ".join(f"`{f}`" for f in fl)
        res[k.split()[0]].append(desc + (" (already in gcloud-go)" if k in go else ""))
    for k in sorted(old):
        if k in new or (parent(k) and parent(k) not in new):
            continue
        res[k.split()[0]].append(f"Removed command `gcloud {k}`" + (" (implemented in gcloud-go)" if k in go else ""))
    for k in sorted(set(old) & set(new)):
        if k not in go:
            continue
        o, n = old[k], new[k]
        for f in sorted(set(n["flags"]) - set(o["flags"])):
            if f.startswith("--"):
                have = " (already in gcloud-go)" if f in go[k] else ""
                res[k.split()[0]].append(f"New flag `{f}` on `gcloud {k}` [{tr(n['ftracks'][f])}]{have}")
        for f in sorted(set(o["flags"]) - set(n["flags"])):
            if f.startswith("--"):
                have = "" if f in go[k] else " (not in gcloud-go)"
                res[k.split()[0]].append(f"Removed flag `{f}` from `gcloud {k}`{have}")
        for f in sorted(set(o["flags"]) & set(n["flags"])):
            a, b = o["flags"][f], n["flags"][f]
            if a and b and a != b:
                s = f"Choices of `{f}` on `gcloud {k}` changed"
                if b - a:
                    s += " — added " + ", ".join(f"`{x}`" for x in sorted(b - a))
                if a - b:
                    s += " — removed " + ", ".join(f"`{x}`" for x in sorted(a - b))
                res[k.split()[0]].append(s)
    ctx.dump("treediff.json", res)
    with open(ctx.path("treediff.md"), "w") as f:
        for t in sorted(res):
            f.write(f"## {t} ({len(res[t])})\n" + "".join(f"- {x}\n" for x in res[t]))
    print(f"{sum(len(v) for v in res.values())} command/flag changes in {len(res)} groups")


# --- srcsummary -----------------------------------------------------------


def cmd_of(rel):
    p = re.sub(r"(/__init__)?\.(py|yaml)$", "", rel[len("surface/"):])
    return " ".join(x.replace("_", "-") for x in p.split("/"))


def lib_files(ctx, ver, sub):
    root = ctx.lib(ver) + sub
    out = set()
    for dp, _, fs in os.walk(root):
        if "/tests" in dp or "__pycache__" in dp:
            continue
        for f in fs:
            if f.endswith((".py", ".yaml")):
                out.add(os.path.relpath(os.path.join(dp, f), ctx.lib(ver)))
    return out


def udiff(a, b):
    return subprocess.run(["diff", "-u", a, b], capture_output=True, text=True, check=False).stdout


def changed_lines(d):
    return [ln for ln in d.splitlines() if ln[:1] in "+-" and not ln.startswith(("+++", "---"))]


def analyze(ctx, rel):
    ch = changed_lines(udiff(ctx.lib(ctx.old) + rel, ctx.lib(ctx.new) + rel))
    add = "\n".join(ln[1:] for ln in ch if ln[0] == "+")
    rem = "\n".join(ln[1:] for ln in ch if ln[0] == "-")
    fa = set(FLAG.findall(add)) | set(YFLAG.findall(add))
    fr = set(FLAG.findall(rem)) | set(YFLAG.findall(rem))
    notes = []
    if fa - fr:
        notes.append("+flags " + " ".join(sorted(fa - fr)))
    if fr - fa:
        notes.append("-flags " + " ".join(sorted(fr - fa)))
    fm = [ln.strip() for ln in add.splitlines() if FMT.search(ln)]
    if fm:
        notes.append("format: " + " | ".join(fm[:3])[:200])
    pa = set(PROP.findall(add)) - set(PROP.findall(rem))
    if pa:
        notes.append("+props " + " ".join(".".join(p) for p in sorted(pa)))
    sig = [ln for ln in ch if ln[1:].strip() and not ln[1:].strip().startswith("#")]
    if sig and all(TRACK.search(ln) or ln[1:].strip().startswith(("@base", "class ", "from ", "import ")) for ln in sig):
        notes.append("track-only")
    return len(ch), notes


def cmd_srcsummary(ctx):
    go = ctx.go_commands()
    tree_text = json.dumps(ctx.load("treediff.json"))
    out = {}
    for t in ctx.load("go_tops.json"):
        if t in TRACKS:
            continue
        u = t.replace("-", "_")
        subs = ["surface/" + u, "googlecloudsdk/command_lib/" + u, "googlecloudsdk/api_lib/" + u]
        lines = []
        for sub in subs:
            o, n = lib_files(ctx, ctx.old, sub), lib_files(ctx, ctx.new, sub)
            surface = sub.startswith("surface")
            for rel in sorted(n - o):
                if surface:
                    c = cmd_of(rel)
                    if c in go:
                        continue
                    known = ("`gcloud " + c) in tree_text
                    lines.append(f"ADDED {rel}  [cmd: {c}]" + (" (in tree diff)" if known else " (HIDDEN/not in tree diff)"))
                else:
                    lines.append(f"ADDED {rel}")
            for rel in sorted(o - n):
                extra = ""
                if surface:
                    c = cmd_of(rel)
                    extra = f"  [cmd: {c}{' IMPLEMENTED' if c in go else ''}]"
                lines.append(f"REMOVED {rel}{extra}")
            for rel in sorted(o & n):
                with open(ctx.lib(ctx.old) + rel, "rb") as fa, open(ctx.lib(ctx.new) + rel, "rb") as fb:
                    if fa.read() == fb.read():
                        continue
                cnt, notes = analyze(ctx, rel)
                tag = " IMPL" if surface and cmd_of(rel) in go else ""
                lines.append(f"CHANGED {rel} ({cnt}){tag} {'; '.join(notes)}")
        if lines:
            out[t] = lines
    ctx.dump("src_summary.json", out)
    with open(ctx.path("src_summary.md"), "w") as f:
        for t in sorted(out):
            f.write(f"## {t} ({len(out[t])})\n" + "".join(ln + "\n" for ln in out[t]))
    print(f"{sum(len(v) for v in out.values())} changed files in {len(out)} groups")


# --- diffs ----------------------------------------------------------------


def hunks(lines):
    cur = None
    for ln in lines:
        if ln.startswith("@@"):
            if cur:
                yield cur
            cur = [ln]
        elif cur is not None:
            cur.append(ln)
    if cur:
        yield cur


def filter_diff(rel, d):
    """Returns the diff of one file without noise-only hunks, or ''."""
    keep = []
    for h in hunks(d.splitlines()):
        ch = [ln for ln in h[1:] if ln[:1] in "+-"]
        if any(not NOISE.match(ln) for ln in ch):
            keep.append("\n".join([h[0]] + ch))
    return f"=== b/{rel}\n" + "\n".join(keep) if keep else ""


def cmd_diffs(ctx):
    os.makedirs(ctx.path("diffs"), exist_ok=True)
    os.makedirs(ctx.path("f"), exist_ok=True)
    eff = {}
    for top, lines in ctx.load("src_summary.json").items():
        raw, filt = [], []
        for ln in lines:
            kind, rel = re.match(r"(CHANGED|ADDED|REMOVED) (\S+)", ln).groups()
            a = ctx.lib(ctx.old) + rel if kind != "ADDED" else "/dev/null"
            b = ctx.lib(ctx.new) + rel if kind != "REMOVED" else "/dev/null"
            d = udiff(a, b)
            if kind == "CHANGED":
                eff[rel] = sum(1 for x in changed_lines(d) if not NOISE.match(x))
            raw.append(f"diff -ruN a/{rel} b/{rel}\n{d}")
            if "/tests/" not in rel:
                fd = filter_diff(rel, d)
                if fd:
                    filt.append(fd)
        with open(ctx.path("diffs", f"{top}.diff"), "w") as f:
            f.write("\n".join(raw))
        with open(ctx.path("f", f"{top}.txt"), "w") as f:
            f.write("\n".join(filt))
    ctx.dump("eff.json", eff)
    print(f"{len(eff)} changed files, {sum(1 for v in eff.values() if v >= 3)} with >= 3 signal lines")


def filtered_block(ctx, rel):
    top = (rel.split("/")[1] if rel.startswith("surface/") else rel.split("/")[2]).replace("_", "-")
    try:
        text = open(ctx.path("f", f"{top}.txt")).read()
    except OSError:
        return None
    for blk in re.split(r"(?m)^(?==== )", text):
        if blk.startswith(f"=== b/{rel}\n"):
            return blk
    return None


def help_only(ctx, rel):
    blk = filtered_block(ctx, rel)
    if not blk:
        return False
    ch = [ln[1:] for ln in blk.splitlines()[1:] if ln[:1] in "+-"]
    code = [ln for ln in ch if not HELP_LINE.match(ln)
            or (CODE_WORD.search(ln) and not re.match(r"\s*['\"]", ln))]
    return bool(ch) and not code


def cmd_show(ctx, rel, cap, sig):
    blk = filtered_block(ctx, rel)
    if blk is None:
        sys.exit(f"no filtered diff for {rel}")
    if sig:
        blk = "\n".join(ln for ln in blk.splitlines() if ln[:1] in "+-" and SIG.search(ln) and len(ln) < 220)
    print(blk[:cap])


# --- small ----------------------------------------------------------------


def cmd_small(ctx):
    visible = set(completion_paths(ctx, ctx.new))
    out = []
    for top, lines in sorted(ctx.load("src_summary.json").items()):
        hid, keep = defaultdict(int), []
        for ln in lines:
            if ln.startswith("ADDED surface/") and "HIDDEN" in ln:
                c = re.search(r"\[cmd: (.*?)\]", ln).group(1)
                c = re.sub(r" --init--$", "", c)
                if "-partials" in c or c in visible:
                    continue
                hid[c] += 1
            elif not ln.startswith("ADDED"):
                keep.append(ln)
        if keep or hid:
            out.append("## " + top)
            out += keep
            out += [f"HIDDEN-ADDED gcloud {c} ({n} files)" for c, n in sorted(hid.items())]
    with open(ctx.path("src_small.md"), "w") as f:
        f.write("\n".join(out) + "\n")
    eff = ctx.load("eff.json")
    impl = [ln for ln in out if " IMPL" in ln and eff.get(ln.split()[1], 0) >= 3]
    print(f"src_small.md: {len(out)} lines; {len(impl)} changed files of implemented commands to review:")
    for ln in impl:
        print("  " + ln.split()[1])


# --- release notes ---------------------------------------------------------


def parse_release_notes(ctx):
    text = open(ctx.sdk(ctx.new, "RELEASE_NOTES")).read().split(f"\n## {ctx.old} ")[0]
    rn, breaking = defaultdict(list), []
    for vblock in re.split(r"(?m)^## ", text)[1:]:
        m = re.match(r"(\S+) \((\S+)\)", vblock)
        if not m:
            continue
        ver, date = m.groups()
        for sblock in re.split(r"(?m)^### ", vblock)[1:]:
            head, _, body = sblock.partition("\n")
            head = head.strip()
            body = re.sub(r"(?m)^\s{2,}[*]\s+", "\x00", body)  # nested bullets
            for b in re.split(r"(?m)^[*]\s+", body)[1:]:
                b = b.split("\n\nSubscribe")[0].strip()
                b = re.sub(r"\s*\n\s*", " ", b)
                b = re.sub(r" ([+-]) ", r"\n  \1 ", b)
                b = re.sub(r"\s*\x00", "\n  - ", b)
                if not b:
                    continue
                if head == "Breaking Changes":
                    am = re.match(r"\*\*\((.*?)\)\*\*\s*(.*)", b, re.S)
                    if am:
                        breaking.append((ver, date, am.group(1), am.group(2)))
                    elif breaking:
                        v0, d0, a0, b0 = breaking[-1]
                        breaking[-1] = (v0, d0, a0, b0 + "\n  - " + b)
                else:
                    rn[head].append((ver, date, b))
    return rn, breaking


# --- gen ------------------------------------------------------------------


def vrange(vers):
    vers = sorted(set(vers), key=vkey)
    return vers[0] if len(vers) == 1 else f"{vers[0]}–{vers[-1]}"


def cmd_gen(ctx):
    rn_area = ctx.areas["release_note_areas"]
    top_area = ctx.areas["top_level_groups"]
    try:
        notes = json.load(open(ctx.path("notes.json")))
    except FileNotFoundError:
        notes = {}
    file_notes, extra = notes.get("files", {}), notes.get("extra", {})
    rn, breaking = parse_release_notes(ctx)
    all_versions = [v for items in rn.values() for v, _, _ in items] + [v for v, _, _, _ in breaking]

    def area_of(top, text):
        if top == "container":
            return "GKE Hub" if re.search(r"\b(fleet|hub)\b", text) else "Kubernetes Engine"
        return top_area.get(top, top)

    treeitems = defaultdict(list)
    for top, lines in ctx.load("treediff.json").items():
        for ln in lines:
            if ln.endswith("(not in gcloud-go)"):
                continue
            if ln.startswith("Removed command") and "(implemented in gcloud-go)" not in ln:
                continue
            a = area_of(top, ln)
            if a:
                treeitems[a].append(ln)

    eff = ctx.load("eff.json")
    srcitems, hidden, cur = defaultdict(list), defaultdict(list), None
    for ln in open(ctx.path("src_small.md")):
        ln = ln.rstrip("\n")
        if ln.startswith("## "):
            cur = ln[3:]
            continue
        if ln.startswith("HIDDEN-ADDED"):
            c = re.match(r"HIDDEN-ADDED gcloud (.*) \(\d+ files\)", ln).group(1)
            a = area_of(cur, c)
            if a:
                hidden[a].append(c)
            continue
        m = re.match(r"CHANGED (\S+) \((\d+)\)( IMPL)? ?(.*)", ln)
        if not m:
            continue  # REMOVED files are covered by the tree diff
        rel, impl, auto = m.group(1), m.group(3), m.group(4)
        a = area_of(cur, rel)
        if not a:
            continue
        if rel in file_notes:
            if file_notes[rel]:
                srcitems[a].append(f"{file_notes[rel]} (`{rel}`)")
            continue
        if eff.get(rel, 99) < 3:
            continue
        desc = f"`{rel}` changed ({eff.get(rel)} lines)"
        if help_only(ctx, rel):
            desc += " — help text only"
        if rel.startswith("surface/") and not impl:
            desc += " — command not in gcloud-go"
        if auto:
            desc += ": " + auto.replace("+flags", "adds flags").replace("-flags", "drops flags").replace("+props", "reads properties")
        srcitems[a].append(desc)
    for a, items in extra.items():
        srcitems[a][:0] = items

    merged = OrderedDict()
    areas = {rn_area.get(h, h) for h in rn} | set(treeitems) | set(srcitems) | set(hidden)
    for a in sorted(areas):
        merged[a] = {"rn": [], "tree": treeitems.get(a, []), "src": srcitems.get(a, []), "hidden": hidden.get(a, [])}
    for head, items in rn.items():
        merged[rn_area.get(head, head)]["rn"].extend((v, d, b, head) for v, d, b in items)

    def collapse(cmds):
        groups = defaultdict(list)
        for c in cmds:
            p = c.rsplit(" ", 1)
            groups[p[0] if len(p) > 1 else c].append(p[-1])
        return ["`gcloud {}` {}".format(g, ", ".join(sorted(v))) for g, v in sorted(groups.items())]

    old, new = ctx.old, ctx.new
    footer = (f"_Generated from the diff between gcloud-python `{old}` and `{new}`. Each checkbox is a discrete change "
              "to evaluate for `gcloud-go`; open a focused PR per checkbox (or small group) referencing this issue. "
              "Items for Python-only packaging or components that gcloud-go does not ship can be closed with a note in "
              "`doc/upstream-sync-notes.md`. Do not remove gcloud-go functionality that goes beyond gcloud-python "
              "(e.g. extended `scc` commands)._")
    issues = []
    for area, d in merged.items():
        if not (d["rn"] or d["tree"] or d["src"] or d["hidden"]):
            continue
        vr = vrange([v for v, _, _, _ in d["rn"]] or all_versions or [new])
        counts = [len(d["rn"]), len(d["tree"]), len(d["src"]) + (1 if d["hidden"] else 0)]
        body = [f"Track gcloud-python `{area}` changes shipped between",
                f"`{old}` (our current baseline) and `{new}` so `gcloud-go` stays in sync.", "",
                f"**Sources:** `reference/google-cloud-sdk-{new}/RELEASE_NOTES`; diff of `reference/google-cloud-sdk-{old}` "
                f"vs `reference/google-cloud-sdk-{new}` (`data/cli/gcloud_completions.py` command tree and `lib/` sources).",
                f"**Change count:** {counts[0]} release-note bullet(s), {counts[1]} command/flag change(s), "
                f"{counts[2]} source-level change(s).", ""]
        if d["rn"]:
            body.append("## Release notes")
            byv = OrderedDict()
            for v, dt, b, h in d["rn"]:
                byv.setdefault((v, dt), []).append((b, h))
            for (v, dt), bs in byv.items():
                body += ["", f"### {v} ({dt})", ""]
                for b, h in bs:
                    pre = f"**({h})** " if rn_area.get(h) == "Components and Packaging" else ""
                    body.append(f"- [ ] {pre}{b}")
            body.append("")
        if d["tree"]:
            body += ["## Command and flag changes (CLI tree diff)", "",
                     "_Release-track promotions are omitted (gcloud-go does not split tracks). Tracks in brackets are "
                     f"where the item appears in {new}. Flag changes are listed only for commands gcloud-go already "
                     "implements; some duplicate release-note bullets above._", ""]
            body += [f"- [ ] {t}" for t in d["tree"]]
            body.append("")
        if d["src"] or d["hidden"]:
            body += ["## Source-level changes not covered above", ""]
            body += [f"- [ ] {s}" for s in d["src"]]
            if d["hidden"]:
                body.append("- [ ] Hidden additions (not in the completion tree): " + "; ".join(collapse(d["hidden"])) + ".")
            body.append("")
        body += ["---", footer]
        issues.append({"title": f"Sync {area} to gcloud-python {vr}", "body": "\n".join(body), "area": area,
                       "counts": counts})

    if breaking:
        bb = ["Track gcloud-python **Breaking Changes** shipped between", f"`{old}` (our current baseline) and `{new}`.", "",
              f"**Sources:** `reference/google-cloud-sdk-{new}/RELEASE_NOTES` (Breaking Changes sections).", ""]
        byv = OrderedDict()
        for v, dt, a, b in breaking:
            byv.setdefault((v, dt), []).append((a, b))
        for (v, dt), bs in byv.items():
            bb += [f"### {v} ({dt})", ""]
            bb += ["- [ ] **({})** {}".format(a, re.sub(r"\s+", " ", b)) for a, b in bs]
            bb.append("")
        bb += ["---", "_Breaking changes need care: gcloud-go behaviour that users rely on may change. Packaging-only "
               "items (Docker images, components, emulator Java requirements) can be closed with a note in "
               "`doc/upstream-sync-notes.md`._"]
        issues.insert(0, {"title": f"Sync Breaking Changes to gcloud-python {vrange([v for v, _, _, _ in breaking])}",
                          "body": "\n".join(bb), "area": "Breaking Changes", "counts": [len(breaking), 0, 0]})

    ctx.dump("issues.json", issues)
    for i in issues:
        print(i["counts"], i["title"], len(i["body"]))
    print(f"{len(issues)} issues -> {ctx.path('issues.json')}")


# --- file -----------------------------------------------------------------


def gh(*args, stdin=None):
    return subprocess.run(["gh", *args], input=stdin, capture_output=True, text=True, cwd=REPO, check=False)


def cmd_file(ctx, label):
    label = label or "sync-" + ctx.new.split(".")[0]
    if label not in gh("label", "list", "--limit", "500", "--json", "name", "--jq", ".[].name").stdout.split():
        r = gh("label", "create", label, "--color", "BFD4F2",
               "--description", f"Track gcloud-python {ctx.old} -> {ctx.new} sync work")
        if r.returncode:
            sys.exit(r.stderr)
    issues = ctx.load("issues.json")
    try:
        done = ctx.load("created.json")
    except FileNotFoundError:
        done = {}
    for i in issues:
        if i["title"] in done:
            continue
        for attempt in range(5):
            r = gh("issue", "create", "--title", i["title"], "--label", label, "--body-file", "-", stdin=i["body"])
            if r.returncode == 0:
                break
            print("retry", i["title"], r.stderr.strip(), flush=True)
            time.sleep(30 * (attempt + 1))
        else:
            sys.exit("failed: " + i["title"])
        done[i["title"]] = r.stdout.strip()
        ctx.dump("created.json", done)
        print(done[i["title"]], i["title"], flush=True)
        time.sleep(2)
    print(f"{len(done)} issues filed with label {label}")


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--old", help="previous gcloud-python version (default: from the doc)")
    p.add_argument("--new", help="new gcloud-python version (default: from the doc)")
    p.add_argument("--reference", help=f"directory holding google-cloud-sdk-<ver>/ (default: $SYNC_REFERENCE_DIR or {DEFAULT_REF})")
    p.add_argument("--work", help="work directory (default: $SYNC_WORK_DIR or /tmp/sync-<new>)")
    p.add_argument("--bin", help="gcloud-go binary (default: bin/gcloud-go)")
    sub = p.add_subparsers(dest="step", required=True)
    for s in ("tree", "treediff", "srcsummary", "diffs", "small", "gen"):
        sub.add_parser(s)
    f = sub.add_parser("file")
    f.add_argument("--label", help="issue label (default: sync-<new major>)")
    s = sub.add_parser("show")
    s.add_argument("rel", help="path under lib/, e.g. surface/compute/ssh.py")
    s.add_argument("--cap", type=int, default=4000)
    s.add_argument("--sig", action="store_true", help="only high-signal lines")
    args = p.parse_args()
    ctx = Ctx(args)
    if args.step == "file":
        cmd_file(ctx, args.label)
    elif args.step == "show":
        cmd_show(ctx, args.rel, args.cap, args.sig)
    else:
        globals()["cmd_" + args.step](ctx)


if __name__ == "__main__":
    main()
