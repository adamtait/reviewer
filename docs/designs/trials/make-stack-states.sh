#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# Builds, on the sandbox repository, the three stack states the recorded
# fixtures lacked (docs/designs/pr-stacks.md, S1 item 8):
#
#   g  a lower layer pushed and the layer above not restacked;
#   h  three layers whose bottom two are merged together and both left behind,
#      so the top layer needs a rebase;
#   i  a layer closed without merging, below an open one.
#
# It works in a fresh clone in a temporary directory, on branches under
# stacks/ off the trunk branch, and refuses to run if any of its branches
# already exist. It pushes to the trunk branch once (state h). It needs gh,
# the gh stack extension (0.3.0 was used) and a token that can push and merge.
#
#   REPO=adamtait/reviewer-sandbox TRUNK=stacks/trunk docs/designs/trials/make-stack-states.sh
#
# It prints the new stacks' numbers, for record-stack-fixtures.sh.
set -euo pipefail

REPO=${REPO:-adamtait/reviewer-sandbox}
TRUNK=${TRUNK:-stacks/trunk}
BRANCHES=(stacks/g1-lower stacks/g2-above stacks/h1-base stacks/h2-middle stacks/h3-top stacks/i1-closed stacks/i2-open)

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git clone -q --branch "$TRUNK" "https://github.com/$REPO.git" "$work/repo"
cd "$work/repo"

for b in "${BRANCHES[@]}"; do
	if git ls-remote --exit-code --heads origin "$b" >/dev/null; then
		echo "make-stack-states: $b already exists on $REPO; delete the old states first" >&2
		exit 1
	fi
done

# write FILE TEXT: replace a file under src/ and stage it.
write() {
	mkdir -p src
	printf '%s\n' "$2" >"src/$1"
	git add -A
}

pr_of() { gh pr view "$1" -R "$REPO" --json number --jq .number; }
stack_of() { gh api "repos/$REPO/pulls/$(pr_of "$1")" --jq .stack.number; }

# build TOP BRANCH...: a stack, one file per layer, submitted as open PRs.
build() {
	git checkout -q "$TRUNK"
	gh stack init --base "$TRUNK" "$1"
	write "${1#stacks/}.ts" "export const layer = \"${1#stacks/}\";"
	git commit -qm "${1#stacks/}: add its file"
	shift
	for b in "$@"; do
		write "${b#stacks/}.ts" "export const layer = \"${b#stacks/}\";"
		gh stack add -m "${b#stacks/}: add its file" "$b"
	done
	gh stack submit --auto --open
}

# g: the lower layer gains a commit by a plain push; the layer above is left
# as it was.
build stacks/g1-lower stacks/g2-above
git checkout -q stacks/g1-lower
write g1-lower.ts 'export const layer = "g1-lower";
export const later = true;'
git commit -qm "g1-lower: a later commit, not restacked"
git push -q origin stacks/g1-lower

# h: the trunk gains a file that conflicts with the top layer's, then the
# bottom two layers are squash-merged together. GitHub's rebase of the top
# layer fails, so it keeps both merged layers' commits.
build stacks/h1-base stacks/h2-middle stacks/h3-top
git checkout -q "$TRUNK"
git pull -q --ff-only origin "$TRUNK"
write h3-top.ts 'export const layer = "conflicts with h3-top";'
git commit -qm "trunk: a file that conflicts with h3-top"
git push -q origin "$TRUNK"
gh stack merge "$(pr_of stacks/h2-middle)" --squash --yes

# i: the bottom layer is closed without merging.
build stacks/i1-closed stacks/i2-open
gh pr close "$(pr_of stacks/i1-closed)" -R "$REPO"

echo "built stacks: g=$(stack_of stacks/g2-above) h=$(stack_of stacks/h3-top) i=$(stack_of stacks/i2-open)"
