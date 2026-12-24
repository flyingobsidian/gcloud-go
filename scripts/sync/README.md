# gcloud-python sync scripts

These scripts automate the mechanical parts of
[`doc/update-reference-python-sdk-version.md`](../../doc/update-reference-python-sdk-version.md):
they compare two reference gcloud-python SDKs and draft one "Sync <Area> to
gcloud-python X–Y" issue per product area, plus one for Breaking Changes.

## Requirements

- Both SDKs extracted to `<reference>/google-cloud-sdk-<version>/`. The default
  reference dir is `~/src/github.com/flyingobsidian/gcloud-go/reference`;
  override it with `--reference` or `SYNC_REFERENCE_DIR`. The scripts only read
  from it.
- `python3` (3.10+), `diff`, `make`, and `gh` (only for filing).

## Usage

```sh
scripts/sync/run.sh                       # versions from the doc
scripts/sync/run.sh --old 594.0.1 --new 596.0.2 --work /tmp/sync-596.0.2
```

`run.sh` builds `bin/gcloud-go` and runs these steps, each of which can also be
run alone with `scripts/sync/sync.py [options] <step>`:

| Step | Output (in the work dir, default `/tmp/sync-<new>`) |
|---|---|
| `tree` | `go_tree.json`: gcloud-go's commands and flags (via `__complete`) |
| `treediff` | `treediff.json`/`.md`: new or removed commands, and flag or choice changes on commands gcloud-go implements; release-track promotions ignored |
| `srcsummary` | `src_summary.json`/`.md`: added/removed/changed `lib/` files for each top-level group |
| `diffs` | `diffs/<group>.diff` (raw), `f/<group>.txt` (track/import/comment noise removed), `eff.json` (signal-line count per file) |
| `small` | `src_small.md`: changed files plus hidden added commands; prints the implemented-command files worth reviewing |
| `gen` | `issues.json`: the issue titles and bodies |
| `file` | creates the issues with `gh` under label `sync-<new major>` (created if missing); progress goes to `created.json`, so an interrupted run can be resumed |

`sync.py show <lib-relative-path> [--sig]` prints the filtered diff for one
file, e.g. `sync.py show surface/compute/ssh.py`.

## Hand-written notes

Automatic bullets just say "`<file>` changed (N lines)", tagged "help text
only" or "command not in gcloud-go" where those apply. Before filing, review the
changed files of implemented commands and the core libraries
(`googlecloudsdk/core`, `calliope`, `api_lib/util`, `command_lib/util`, which
`srcsummary` doesn't cover), then write `<work>/notes.json`:

```json
{
  "files": {
    "surface/storage/rsync.py": "`storage rsync`: new `--storage-class` for destination objects.",
    "surface/compute/config_ssh.py": "Help text only.",
    "surface/run/jobs/delete.py": null
  },
  "extra": {
    "Google Cloud CLI": ["Properties: new hidden `core/...` ..."]
  }
}
```

- `files` replaces the automatic bullet for a file; `null` drops it.
- `extra` adds bullets at the top of an area's source-level section.

Then rerun `sync.py gen` and check `issues.json` before running `sync.py file`.

## Product areas

`areas.json` maps release-note headings and gcloud top-level groups to issue
areas. `container` is split between "GKE Hub" (fleet/hub) and "Kubernetes
Engine" in code. A group that isn't mapped uses its own name; add a mapping when
`gen` prints a raw group name as an area.
