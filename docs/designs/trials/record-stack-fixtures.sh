#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
#
# Records every fixture stack with tools/recordstack into
# internal/workspace/stacks/testdata (docs/designs/pr-stacks.md, S1 item 8).
# Run it from the repository root, with GH_TOKEN set. Each stack is recorded
# into a temporary directory and replaces the old fixture only once it is
# complete.
#
# The stacks are live, so a new recording can differ from the last: read each
# changed labels.json by hand before committing it, as the first was.
#
#   docs/designs/trials/record-stack-fixtures.sh            # every stack
#   docs/designs/trials/record-stack-fixtures.sh adamtait/reviewer-sandbox:13
set -euo pipefail

STACKS=(
	adamtait/reviewer:3
	adamtait/reviewer:29
	adamtait/reviewer:38
	adamtait/reviewer-sandbox:13
	adamtait/reviewer-sandbox:16
	adamtait/reviewer-sandbox:27
	adamtait/reviewer-sandbox:30
	# Built by make-stack-states.sh: g, h and i.
	adamtait/reviewer-sandbox:33
	adamtait/reviewer-sandbox:37
	adamtait/reviewer-sandbox:40
	# Built by make-long-stack.sh: 50 layers, for E4 and Goal 7.
	adamtait/reviewer-sandbox:91
)
if [ $# -gt 0 ]; then
	STACKS=("$@")
fi

export GITHUB_API_URL=${GITHUB_API_URL:-https://api.github.com}
out=internal/workspace/stacks/testdata
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for s in "${STACKS[@]}"; do
	repo=${s%:*}
	n=${s##*:}
	name="${repo/\//-}-$n"
	go run ./tools/recordstack -repo "$repo" -stack "$n" -out "$tmp/$name"
	rm -rf "${out:?}/$name"
	mv "$tmp/$name" "$out/$name"
done
