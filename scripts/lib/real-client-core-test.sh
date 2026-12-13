# Sourced by the real-client harness. Avoid empty arrays under Bash 3.2 nounset.
run_core_test() {
  local binary="$1" endpoint="$2" client="$3"
  if [[ "${MCP_INTEROP_TEST_TIMEOUT:-0}" == "1" ]]; then
    run_network_isolated "$binary" test "$endpoint" --client "$client" --json --timeout 45s
  else
    run_network_isolated "$binary" test "$endpoint" --client "$client" --json
  fi
}
