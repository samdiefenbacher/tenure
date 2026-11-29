#!/usr/bin/env bash
# Smoke-tests a running Tenure container: health, auth, the seeded course, and the code runner sandbox
# (every toolchain works, code runs as "nobody", and the server's secrets are invisible to it).
#
#   BASE=http://localhost:8080 PASSWORD=... CANARY=... scripts/smoke.sh
set -euo pipefail
BASE=${BASE:-http://localhost:8080}
PASSWORD=${PASSWORD:?set PASSWORD}
CANARY=${CANARY:?set CANARY to a value that was passed to the container as a secret}

fail() { echo "FAIL: $*" >&2; exit 1; }
ok() { echo "ok - $*"; }

for _ in $(seq 1 90); do curl -fs "$BASE/api/health" >/dev/null && break; sleep 1; done
curl -fs "$BASE/api/health" >/dev/null || fail "server never became healthy"
ok "health"

[ "$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/courses")" = 401 ] || fail "API reachable without logging in"
ok "API requires a session"

jar=$(mktemp)
curl -fs -c "$jar" -H 'content-type: application/json' -d "$(jq -n --arg p "$PASSWORD" '{password:$p}')" "$BASE/api/login" >/dev/null || fail "login"
api() { curl -fs -b "$jar" -H 'content-type: application/json' "$@"; }
ok "login"

api "$BASE/api/meta" | jq -e '.languages | to_entries | all(.value)' >/dev/null || fail "missing toolchains: $(api "$BASE/api/meta" | jq -c .languages)"
ok "all five toolchains installed"

api "$BASE/api/courses" | jq -e 'map(.title) | any(test("Orientation"))' >/dev/null || fail "seeded orientation course missing"
ok "orientation course seeded"

curl -fs "$BASE/some/client/route" | grep -q '<div id="app"' || fail "SPA fallback does not serve index.html"
ok "frontend served"

run() { api -d "$(jq -n --arg l "$1" --arg c "$2" --arg s "${3:-}" '{language:$l,code:$c,stdin:$s}')" "$BASE/api/run"; }

declare -A PROGRAMS=(
  [python]=$'print("hello", input())'
  [javascript]=$'console.log("hello " + require("fs").readFileSync(0, "utf8").trim())'
  [go]=$'package main\nimport "fmt"\nfunc main() { var s string; fmt.Scan(&s); fmt.Println("hello", s) }'
  [cpp]=$'#include <iostream>\n#include <string>\nint main() { std::string s; std::cin >> s; std::cout << "hello " << s << std::endl; }'
  [java]=$'import java.util.Scanner;\npublic class Main { public static void main(String[] a) { System.out.println("hello " + new Scanner(System.in).next()); } }'
)
for lang in python javascript go cpp java; do
  out=$(run "$lang" "${PROGRAMS[$lang]}" "tenure")
  got=$(jq -r '.run.stdout // empty' <<<"$out" | tr -d '\r' | sed 's/[[:space:]]*$//')
  [ "$got" = "hello tenure" ] || fail "$lang run: $out"
  ok "runs $lang"
done

uid=$(run python 'import os; print(os.getuid())' | jq -r .run.stdout | tr -d '[:space:]')
[ "$uid" = 65534 ] || fail "submissions run as uid $uid, expected nobody (65534)"
ok "submissions run as nobody"

env_out=$(run python 'import os; print(dict(os.environ))' | jq -r '.run.stdout + .run.stderr')
grep -q "$CANARY" <<<"$env_out" && fail "secret visible in the submission's environment"
ok "environment scrubbed"

proc_out=$(run python "print(open('/proc/1/environ').read())" | jq -r '.run.stdout + .run.stderr')
grep -q "$CANARY" <<<"$proc_out" && fail "secret readable from /proc/1/environ"
ok "server environment unreadable"

loop=$(run python $'while True:\n    pass')
jq -e '.run.timedOut' <<<"$loop" >/dev/null || fail "infinite loop was not stopped: $loop"
ok "infinite loop killed"

echo "smoke test passed"
