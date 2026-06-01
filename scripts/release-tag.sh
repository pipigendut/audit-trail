#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
SDK="${1:-}"

case "$SDK" in
  go)
    VERSION="$(cat "$ROOT/sdk/go/VERSION")"
    TAG="sdk/go/v$VERSION"
    ;;
  ruby)
    VERSION="$(cat "$ROOT/sdk/ruby/VERSION")"
    TAG="ruby/v$VERSION"
    ;;
  *)
    echo "usage: scripts/release-tag.sh go|ruby" >&2
    exit 2
    ;;
esac

"$ROOT/scripts/check-version.sh" "$SDK"

if git rev-parse "$TAG" >/dev/null 2>&1; then
  echo "tag already exists: $TAG" >&2
  exit 1
fi

echo "create tag:"
echo "  git tag $TAG"
echo "  git push origin $TAG"
