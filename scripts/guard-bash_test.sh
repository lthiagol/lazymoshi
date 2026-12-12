#!/usr/bin/env bash
# Cases for scripts/guard-bash.sh; run by `make guard-test` (part of `make ci`).
set -u
g="$(dirname "$0")/guard-bash.sh"
fail=0
deny=(
	"moshi-hook install --target claude"
	"moshi-hook uninstall --target claude --local"
	"moshi-hook set mute-push on"
	"moshi-hook update --version v1"
	"moshi-hook service restart"
	"moshi-hook e2ee rotate"
	"moshi-hook host revoke abc"
	"moshi-hook pair --token x"
	"moshi-hook unpair"
	"moshi-hook doctor -y"
	"moshi-hook notify hi"
	"moshi-hook usage --sync"
	"moshi-hook servers kill 3000"
	"/opt/homebrew/bin/moshi-hook install"
	"go test ./... && moshi-hook update"
	"brew services restart moshi-hook"
	"systemctl --user restart moshi-hook"
)
allow=(
	"moshi-hook status --json"
	"moshi-hook doctor --json"
	"moshi-hook probe --json"
	"moshi-hook set"
	"moshi-hook usage"
	"moshi-hook cwd-list --json --limit 20"
	"moshi-hook logs -n 50"
	"moshi-hook e2ee status"
	"moshi-hook host list"
	"moshi-hook version"
	"brew services info moshi-hook --json"
	"systemctl --user status moshi-hook"
	"make ci"
	"grep -rn 'install' internal"
)
for c in "${deny[@]}"; do
	if "$g" --check "$c" 2>/dev/null; then echo "FAIL: allowed: $c"; fail=1; fi
done
for c in "${allow[@]}"; do
	if ! "$g" --check "$c" 2>/dev/null; then echo "FAIL: blocked: $c"; fail=1; fi
done
# The hook input path: JSON on stdin, exit 2 blocks.
echo '{"tool_input":{"command":"moshi-hook unpair"}}' | "$g" 2>/dev/null
[ $? -eq 2 ] || { echo "FAIL: stdin JSON not blocked"; fail=1; }
[ $fail -eq 0 ] && echo "guard-bash: ok"
exit $fail
