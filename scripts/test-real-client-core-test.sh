#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$root/scripts/lib/real-client-core-test.sh"
run_network_isolated() {
  printf '<%s>' "$@"
  return 7
}
check() {
  local actual rc=0 expected="$1"
  actual=$(run_core_test '/tmp/test binary' 'http://127.0.0.1:1234/mcp' codex) || rc=$?
  [[ "$rc" == 7 && "$actual" == "$expected" ]] || { echo "unexpected core invocation: rc=$rc args=$actual" >&2; exit 1; }
}
base='</tmp/test binary><test><http://127.0.0.1:1234/mcp><--client><codex><--json>'
unset MCP_INTEROP_TEST_TIMEOUT
check "$base"
MCP_INTEROP_TEST_TIMEOUT=0
check "$base"
MCP_INTEROP_TEST_TIMEOUT=1
check "$base<--timeout><45s>"
echo 'real-client core invocation tests: PASS'
