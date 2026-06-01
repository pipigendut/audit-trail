#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
SDK="${1:-}"

usage() {
  echo "usage: scripts/check-version.sh go|ruby" >&2
  exit 2
}

semver() {
  printf "%s" "$1" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$'
}

case "$SDK" in
  go)
    VERSION="$(cat "$ROOT/sdk/go/VERSION")"
    semver "$VERSION" || {
      echo "sdk/go/VERSION must be MAJOR.MINOR.PATCH, got: $VERSION" >&2
      exit 1
    }
    GO_DIRECTIVE="$(sed -n 's/^go //p' "$ROOT/sdk/go/go.mod")"
    if [ "$GO_DIRECTIVE" != "1.25.0" ]; then
      echo "sdk/go/go.mod must use go 1.25.0, got: $GO_DIRECTIVE" >&2
      exit 1
    fi
    MODULE="$(sed -n 's/^module //p' "$ROOT/sdk/go/go.mod")"
    case "$VERSION" in
      0.*|1.*)
        EXPECTED="github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go"
        ;;
      *)
        MAJOR="${VERSION%%.*}"
        EXPECTED="github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go/v$MAJOR"
        ;;
    esac
    if [ "$MODULE" != "$EXPECTED" ]; then
      echo "go.mod module mismatch for version $VERSION" >&2
      echo "expected: $EXPECTED" >&2
      echo "actual:   $MODULE" >&2
      exit 1
    fi
    echo "go version ok: $VERSION"
    echo "go tag: sdk/go/v$VERSION"
    ;;
  ruby)
    VERSION="$(cat "$ROOT/sdk/ruby/VERSION")"
    semver "$VERSION" || {
      echo "sdk/ruby/VERSION must be MAJOR.MINOR.PATCH, got: $VERSION" >&2
      exit 1
    }
    RUBY_VERSION="$(ruby -I "$ROOT/sdk/ruby/lib" -raudittrail -e 'puts Audittrail::VERSION')"
    if [ "$RUBY_VERSION" != "$VERSION" ]; then
      echo "Audittrail::VERSION mismatch" >&2
      echo "expected: $VERSION" >&2
      echo "actual:   $RUBY_VERSION" >&2
      exit 1
    fi
    ruby -e 'gemspecs = ARGV; gemspecs.each { |path| spec = Gem::Specification.load(path); abort("#{path} must require Ruby >= 3.1.2") unless spec.required_ruby_version.to_s == ">= 3.1.2" }' \
      "$ROOT/sdk/ruby/audittrail.gemspec" \
      "$ROOT/sdk/ruby/audittrail-rails.gemspec"
    echo "ruby version ok: $VERSION"
    echo "ruby tag: ruby/v$VERSION"
    ;;
  *)
    usage
    ;;
esac
