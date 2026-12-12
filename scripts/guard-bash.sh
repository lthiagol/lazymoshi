#!/usr/bin/env bash
# Claude Code PreToolUse hook for Bash (AGENTS.md hard rule 1): refuse moshi-hook,
# brew services and systemctl writes, because this machine runs a real, paired
# moshi-hook daemon. Reads the hook JSON on stdin; exit 2 blocks the command.
# Usage outside the hook: scripts/guard-bash.sh --check '<command>'.
set -u
if [ "${1:-}" = "--check" ]; then
	cmd=$2
else
	cmd=$(jq -r '.tool_input.command // ""')
fi

moshi='(^|[[:space:]/])moshi-hook[[:space:]]+'
deny=(
	"${moshi}(install|uninstall|update|pair|unpair|notify|ask|job)([[:space:]]|$)"
	"${moshi}set[[:space:]]+[^[:space:]-][^[:space:]]*[[:space:]]+[^[:space:]]"
	"${moshi}service[[:space:]]+(install|restart|uninstall)"
	"${moshi}e2ee[[:space:]]+(enable|disable|rotate)"
	"${moshi}host[[:space:]]+([^l[:space:]]|l[^i]|li[^s]|lis[^t])"
	"${moshi}doctor([[:space:]].*)?[[:space:]](-y|--yes)([[:space:]]|$)"
	"${moshi}usage([[:space:]].*)?[[:space:]]--sync"
	"${moshi}servers[[:space:]]+kill"
	"(^|[[:space:]])brew[[:space:]]+services[[:space:]]+(start|stop|restart|run|kill|cleanup)"
	"(^|[[:space:]])systemctl[[:space:]]+(--user[[:space:]]+)?(start|stop|restart|reload|enable|disable|kill|mask|unmask|daemon-reload|edit|set-property)"
)

# Check each simple command of the line on its own.
while IFS= read -r seg; do
	for re in "${deny[@]}"; do
		if [[ $seg =~ $re ]]; then
			echo "blocked by AGENTS.md rule 1 (real paired moshi-hook daemon): ${seg}" >&2
			echo "Read-only commands only: status --json, doctor --json, probe --json, set, usage, cwd-list, logs -n N, e2ee status, host list, version." >&2
			exit 2
		fi
	done
done < <(printf '%s\n' "$cmd" | sed -E 's/(&&|\|\||;|\|)/\n/g')
exit 0
