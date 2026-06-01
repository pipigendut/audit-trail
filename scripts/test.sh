#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"

cd "$ROOT/sdk/go"
GOCACHE="${GOCACHE:-/private/tmp/audittrail-gocache}" go test ./...

cd "$ROOT"
"$ROOT/scripts/check-version.sh" go
"$ROOT/scripts/check-version.sh" ruby
ruby -c sdk/ruby/lib/audittrail.rb
ruby -c sdk/ruby/lib/audittrail/rails.rb
ruby -c sdk/ruby/lib/audittrail/rails/controller.rb
ruby -c sdk/ruby/lib/audittrail/rails/middleware.rb
ruby -c sdk/ruby/lib/audittrail/rails/railtie.rb
ruby -I sdk/ruby/lib sdk/ruby/test/audittrail_test.rb
