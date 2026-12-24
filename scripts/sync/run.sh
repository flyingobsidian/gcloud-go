#!/usr/bin/env bash
# Run the mechanical steps of doc/update-reference-python-sdk-version.md.
#
# Usage: scripts/sync/run.sh [--old X] [--new Y] [--reference DIR] [--work DIR]
#
# Versions default to those in the doc. Builds bin/gcloud-go, then runs every
# step up to and including `gen`. Review the output, add hand-written notes to
# <work>/notes.json, rerun `sync.py gen`, then file with `sync.py file`.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo="$(cd "${here}/../.." && pwd)"

make -C "${repo}" build >/dev/null

for step in tree treediff srcsummary diffs small gen; do
	echo "== ${step}"
	python3 "${here}/sync.py" "$@" "${step}"
done

cat <<'EOF'

Next:
  1. Read the release notes, treediff.md and src_small.md in the work dir.
  2. For implemented commands and core libraries, inspect diffs with
     `scripts/sync/sync.py show <lib-relative-path>` and record findings in
     <work>/notes.json ("files" and "extra"; see scripts/sync/README.md).
  3. Rerun `scripts/sync/sync.py gen` and review issues.json.
  4. File the issues: `scripts/sync/sync.py file`.
EOF
