#!/bin/bash

# The exit code of modo must survive the pipe to gsed.
set -o pipefail

testdatadir="./script/testdata"
jobs="${TEST_JOBS:-$(getconf _NPROCESSORS_ONLN)}"
msg="\033[0;32mOK\033[0m"
code=0
total_tests=0
passed_count=0
failed_count=0

workdir=$(mktemp -d) || exit 1
trap 'rm -rf "$workdir"' EXIT

# Holds one line per free worker. bash 3.2 on macOS has no `wait -n`.
mkfifo "$workdir/workers"
exec 9<>"$workdir/workers"
for ((i = 0; i < jobs; i++)); do echo >&9; done

assertexec() {
  assert "$1" "$2" 0
}

# The program must fail to compile or run, and print the expected message.
asserterror() {
  assert "$1" "$2" 1
}

assertfile() {
  assert "$(cat "$testdatadir/$1")" "$2" 0
}

# Starts the test in the background and leaves "@result <number>" where its result belongs.
assert() {
  ((total_tests++))
  echo "@result $total_tests"

  read -r -u 9
  {
    check "$1" "$2" "$3" >"$workdir/$total_tests.out" 2>&1 && touch "$workdir/$total_tests.passed"
    echo >&9
  } &
}

check() {
  local input="$1" expected="$2" expected_exit_code="$3"
  local actual_output actual_exit_code
  actual_output=$(./generated/test/modo run --exec "$input" |gsed ':a;N;$!ba;s/\n/\\\\n/g')
  actual_exit_code="$?"

  if [ "$actual_exit_code" -eq "$expected_exit_code" ] && [ "$expected" = "$actual_output" ]; then
    echo -e "$input => $actual_output \033[0;32mOK\033[0m"
  else
    echo -e "$input \033[0;31mNG\033[0m\\nwant: $expected (exit $expected_exit_code)\\nhave: $actual_output (exit $actual_exit_code)"
    return 1
  fi
}

# Runs the tests started by function $1, then prints the results in the order they were written.
run-tests() {
  "$1" >"$workdir/log"
  wait

  local line number
  while IFS= read -r line; do
    if [[ "$line" != "@result "* ]]; then
      echo "$line"
      continue
    fi
    number="${line#@result }"
    cat "$workdir/$number.out"
    if [ -e "$workdir/$number.passed" ]; then
      ((passed_count++))
    else
      ((failed_count++))
      msg="\033[0;31mNG\033[0m"
      code=1
    fi
  done <"$workdir/log"
}

build-compiler(){
  mkdir -p ./generated/test
  # Without the exit, the tests would run against an old binary.
  go build -o ./generated/test/modo ./cmd/modo || exit 1
  echo -e "\033[0;32mcompiled!\033[0m"
}

summary(){
  echo -e "\n------------------------"
  echo -e "summary: $msg, total: $total_tests, passed: $passed_count, failed: $failed_count"
  echo -e "------------------------"
}
