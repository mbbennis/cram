#!/usr/bin/env bash
# Initialise a cram test environment.
#
# Usage (from the repo root):
#   source scripts/init-test-env.sh
#
# Creates ./cram.yaml, exports the env vars it references, and stores a
# macOS Keychain secret under service "cram" so the keyring source works.

# Detect sourcing (bash and zsh).
_sourced=0
if [ -n "${ZSH_VERSION:-}" ]; then
  case ${ZSH_EVAL_CONTEXT:-} in *:file*) _sourced=1;; esac
elif [ -n "${BASH_VERSION:-}" ]; then
  (return 0 2>/dev/null) && _sourced=1
fi
if [ "$_sourced" -eq 0 ]; then
  echo "init-test-env.sh: must be sourced — try: source scripts/init-test-env.sh" >&2
  exit 1
fi
unset _sourced

# Require repo root so we don't write cram.yaml somewhere unexpected.
if ! grep -q "module github.com/mbbennis/cram" go.mod 2>/dev/null; then
  echo "init-test-env.sh: must be sourced from the cram repo root" >&2
  return 1
fi

export CRAM_TEST_USER="matt@example.com"
export CRAM_TEST_PASS="hunter2"

_keyring_ok=0
if command -v security >/dev/null 2>&1; then
  if security add-generic-password -U -s cram -a test-keyring -w "keyringSecret" 2>/dev/null; then
    _keyring_ok=1
  fi
fi

cat > cram.yaml <<'YAML'
defaults:
  iterations: 2
  attempts: 0
  shuffle: true

secrets:
  - name: Test — username
    source: env
    value: CRAM_TEST_USER
    mask: false

  - name: Test — password
    source: env
    value: CRAM_TEST_PASS

  - name: Test — keyring
    source: keyring
    value: test-keyring
YAML

echo "[ok] wrote cram.yaml"
echo "[ok] exported CRAM_TEST_USER=$CRAM_TEST_USER"
echo "[ok] exported CRAM_TEST_PASS=$CRAM_TEST_PASS"
if [ "$_keyring_ok" -eq 1 ]; then
  echo "[ok] stored keychain secret cram/test-keyring=keyringSecret"
else
  echo "[warn] skipped keychain secret (security CLI unavailable or failed)"
  echo "       remove the keyring secret from cram.yaml if you don't want it"
fi
unset _keyring_ok

echo
echo "Ready. Run: ./cram"
