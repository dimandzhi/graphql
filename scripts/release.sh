#!/usr/bin/env bash
# Works out and checks the release tag of HEAD: the upstream version (the latest
# upstream tag merged into HEAD) plus the fork's own version (.version),
# component-wise: upstream v0.8.1 + .version 0.1.0 = v0.9.1.
#
#   scripts/release.sh          check, print the tag
#   scripts/release.sh --tag    check, then create the annotated tag locally
#                               (push it yourself: git push origin <tag>)
#
# Upstream tags must be fetched into refs/upstream-tags/*, not refs/tags/*:
#   git config --add remote.upstream.fetch '+refs/tags/*:refs/upstream-tags/*'
#   git config remote.upstream.tagOpt --no-tags
#   git fetch upstream
set -euo pipefail

die() { echo "release: $*" >&2; exit 1; }

create=false
case "${1:-}" in
'') ;;
--tag) create=true ;;
*) die "usage: $0 [--tag]" ;;
esac

cd "$(git rev-parse --show-toplevel)"

semver='^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'

# The fork's own version, as committed.
fork=$(git show HEAD:.version 2>/dev/null | tr -d '[:space:]') || true
[[ -n $fork ]] || die ".version is missing in HEAD"
[[ $fork =~ $semver ]] || die ".version: '$fork' is not MAJOR.MINOR.PATCH"
f=("${BASH_REMATCH[@]:1:3}")
(( f[0] > 0 || f[1] > 0 )) || die ".version: '$fork' is below 0.1.0"

# The upstream version: the latest upstream tag merged into HEAD.
upstream_tag=$(git for-each-ref --merged HEAD --sort=-v:refname --format='%(refname:lstrip=2)' refs/upstream-tags |
	grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -1 || true)
[[ -n $upstream_tag ]] || die "no upstream tag in refs/upstream-tags is merged into HEAD; fetch upstream's tags (see $0)"
[[ ${upstream_tag#v} =~ $semver ]] || die "upstream tag '$upstream_tag' is not vMAJOR.MINOR.PATCH"
u=("${BASH_REMATCH[@]:1:3}")

tag="v$((u[0] + f[0])).$((u[1] + f[1])).$((u[2] + f[2]))"
echo "upstream $upstream_tag + .version $fork = $tag"

# Module path: a major version of 2 or more needs the /vN suffix.
major=$((u[0] + f[0]))
module=$(sed -n 's/^module[[:space:]]*//p' go.mod)
if (( major >= 2 )); then
	[[ $module == */v$major ]] || die "tag $tag needs module path .../v$major in go.mod, it is $module"
fi

# HEAD isn't released yet. If it is, its tag minus .version must be the
# upstream tag.
released=$(git tag --points-at HEAD --list 'v[0-9]*')
if [[ -n $released ]]; then
	[[ $released == "$tag" ]] || die "HEAD is released as $released, not $tag: its .version or upstream tag differ"
	echo "ok: HEAD is released as $tag"
	exit 0
fi

# The release commit is clean.
[[ -z $(git status --porcelain --untracked-files=no) ]] || die "the working tree has uncommitted changes"

# The tag is free, locally and on origin. Never move a published tag: raise
# .version's patch until it's free.
if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
	die "tag $tag exists locally (another commit); raise .version's patch until the tag is free"
fi
rc=0
git ls-remote --exit-code --tags origin "refs/tags/$tag" >/dev/null || rc=$?
case $rc in
0) die "tag $tag exists on origin; raise .version's patch until the tag is free" ;;
2) ;; # not found
*) die "can't list origin's tags" ;;
esac

# Releases go forward: the tag is above the fork's latest tag.
latest=$(git tag --list 'v[0-9]*' --sort=-v:refname | head -1)
if [[ -n $latest ]]; then
	highest=$(printf '%s\n%s\n' "$latest" "$tag" | sort -V | tail -1)
	[[ $highest == "$tag" ]] || die "tag $tag is not above the latest tag $latest"
fi

if $create; then
	git tag -a "$tag" -m "$tag: upstream $upstream_tag + fork $fork"
	echo "created $tag; publish it with: git push origin $tag"
else
	echo "ok: create it with $0 --tag"
fi
