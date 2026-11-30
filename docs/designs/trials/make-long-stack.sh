#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# Builds, on the sandbox repository, a 50-layer stack for experiment E4 and
# Goal 7's hand check (docs/designs/pr-stacks.md, S3 items 6 and 8).
#
# The bottom layer adds five shared files of 60 lines each, full of the lines
# a diff finds hardest to place: closing braces, blank lines, repeated calls.
# Every later layer adds a file of its own and edits two of the shared files:
# it replaces a line, inserts two, and deletes one, at places that move from
# layer to layer, so most layers overlap edits made below them. Every fifth
# layer makes its change in two commits that touch the same lines twice.
#
# It works in a fresh clone in a temporary directory, on branches
# stacks/long-01 to stacks/long-50 off the trunk branch, and refuses to run if
# the first of them exists. It does not touch the trunk. It needs gh, the
# gh stack extension (0.3.0 was used) and python3.
#
#   REPO=adamtait/reviewer-sandbox TRUNK=stacks/trunk docs/designs/trials/make-long-stack.sh
set -euo pipefail

REPO=${REPO:-adamtait/reviewer-sandbox}
TRUNK=${TRUNK:-stacks/trunk}
LAYERS=${LAYERS:-50}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git clone -q --branch "$TRUNK" "https://github.com/$REPO.git" "$work/repo"
cd "$work/repo"
if git ls-remote --exit-code --heads origin stacks/long-01 >/dev/null; then
	echo "make-long-stack: stacks/long-01 already exists on $REPO" >&2
	exit 1
fi

# edit LAYER STEP: the deterministic edits of one layer (step 2 is a second
# commit's).
edit() {
	python3 - "$1" "$2" <<'PY'
import sys, pathlib
layer, step = int(sys.argv[1]), int(sys.argv[2])
base = pathlib.Path("src/long")
base.mkdir(parents=True, exist_ok=True)
names = [f"shared-{c}.ts" for c in "abcde"]
if layer == 1:
    for i, name in enumerate(names):
        lines = []
        for f in range(10):
            lines += [f"export function {name[7]}{f}(x: number): number {{", "  if (x > 0) {",
                      f"    return x + {f};", "  }", "  return 0;", "}"]
        (base / name).write_text("\n".join(lines) + "\n")
    (base / "layer-01.ts").write_text('export const layer = 1;\n')
    sys.exit(0)
(base / f"layer-{layer:02d}.ts").write_text(f"export const layer = {layer};\n}}\n\n")
for k, name in enumerate([names[layer % 5], names[(layer * 3 + 1) % 5]]):
    path = base / name
    lines = path.read_text().split("\n")[:-1]
    n = len(lines)
    at = (layer * 7 + k * 13 + step * 5) % n
    lines[at] = f"    return x * {layer};  // layer {layer}"
    ins = (layer * 3 + k * 17 + step) % (n + 1)
    lines[ins:ins] = ["  }", f"  // layer {layer} step {step}"]
    gone = (layer * 11 + k * 5 + step * 3) % len(lines)
    del lines[gone]
    path.write_text("\n".join(lines) + "\n")
PY
}

git checkout -q "$TRUNK"
gh stack init --base "$TRUNK" stacks/long-01
edit 1 1
git add -A
git commit -qm "long-01: the shared files"
for i in $(seq 2 "$LAYERS"); do
	branch=$(printf 'stacks/long-%02d' "$i")
	edit "$i" 1
	gh stack add -Am "long-$(printf %02d "$i"): edit the shared files" "$branch" >/dev/null
	if [ $((i % 5)) -eq 0 ]; then
		edit "$i" 2
		git commit -qam "long-$(printf %02d "$i"): a second pass over the same lines"
	fi
done
gh stack submit --auto --open
echo "built stack: $(gh api "repos/$REPO/pulls/$(gh pr view stacks/long-01 -R "$REPO" --json number --jq .number)" --jq .stack.number)"
