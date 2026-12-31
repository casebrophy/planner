#!/usr/bin/env bash
#
# Read-only SSH login for checking on the planner from another machine.
#
#   sudo bash planner-watch.sh install 'ssh-ed25519 AAAA...'   # the PUBLIC key
#   sudo bash planner-watch.sh remove
#
# Whatever the client asks for, the login can only run the checks named in
# CHECKS below. It has no password, no terminal, no file transfer, no port
# forwarding, and is not in the docker group. Running install again replaces the
# key and the list of checks.
#
# This never edits /etc/ssh, restarts SSH, or touches another user's keys, so it
# can't lock anyone out.
set -euo pipefail
umask 022
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

LOGIN="planner-watch"
LOGIN_HOME="/var/lib/planner-watch"
GATE="/usr/local/sbin/planner-watch-gate"     # runs as the login, picks a check
CHECK="/usr/local/sbin/planner-watch-check"   # runs as root, does the check
SUDOERS="/etc/sudoers.d/planner-watch"
CHECKS="status host deploy errors backend frontend db whisper ollama"

fail() {
    echo "ERROR: $*" >&2
    exit 1
}

# An account of the same name that this script didn't make is left alone.
require_own_login() {
    [ "$(getent passwd "$LOGIN" | cut -d: -f6)" = "$LOGIN_HOME" ] ||
        fail "a different '$LOGIN' account already exists. Nothing was changed."
}

# The first of the two gates. SSH runs this in place of what the client asked
# for. The request is only ever compared with the list, never run.
write_gate() {
    cat > "$GATE" <<GATE_EOF
#!/bin/sh
# Installed by planner-watch.sh.
case "\${SSH_ORIGINAL_COMMAND:-}" in
    ${CHECKS// /|})
        exec /usr/bin/sudo -n $CHECK "\$SSH_ORIGINAL_COMMAND"
        ;;
esac
echo "Checks: $CHECKS" >&2
exit 2
GATE_EOF
    chown root:root "$GATE"
    chmod 755 "$GATE"
}

# The checks themselves. Every command is fixed, and only reads.
write_check() {
    cat > "$CHECK" <<'CHECK_EOF'
#!/usr/bin/env bash
# Installed by planner-watch.sh.
set -uo pipefail
export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin

CONTAINERS=(compose-backend-1 compose-frontend-1 compose-db-1 compose-whisper-1 planner-ollama)

# Second line of defence, in case a secret ever reaches a log.
redact() {
    sed -E \
        -e 's#(://)[^/@[:space:]]+@#\1[hidden]@#g' \
        -e 's#(gh[a-z]_|github_pat_|sk-|AGE-SECRET-KEY-)[A-Za-z0-9_-]+#[hidden]#g' \
        -e 's#(bearer|basic|token)[[:space:]]+[A-Za-z0-9._~+/=-]{12,}#\1 [hidden]#gI' \
        -e 's#((password|passwd|secret|token|api[_-]?key)[a-z_]*"?[[:space:]]*[:=][[:space:]]*"?)[^",[:space:]]+#\1[hidden]#gI'
}

logs() {
    timeout 30 docker logs --timestamps --tail 300 "$1" 2>&1 | redact
}

case "${1:-}" in
status)
    # Named fields only: a full "docker inspect" would print the secrets.
    for c in "${CONTAINERS[@]}"; do
        timeout 10 docker inspect --type container --format \
            '{{.Name}} state={{.State.Status}} health={{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}} exit={{.State.ExitCode}} oom={{.State.OOMKilled}} restarts={{.RestartCount}} started={{.State.StartedAt}} image={{.Config.Image}}' \
            "$c" 2>&1
    done
    echo
    for c in "${CONTAINERS[@]}"; do
        timeout 20 docker stats --no-stream --format \
            '{{.Name}} cpu={{.CPUPerc}} mem={{.MemUsage}}' "$c" 2>&1
    done
    echo
    for u in planner-deploy.timer planner-backup.timer planner-sidecar.service; do
        echo "$u $(systemctl is-active "$u" 2>&1)"
    done
    ;;
host)
    uptime
    echo
    free -h
    echo
    df -h /
    echo
    echo "cpu: $(nproc) x $(sed -n 's/^model name[[:space:]]*: //p' /proc/cpuinfo | head -1)"
    for flag in avx avx2 fma f16c; do
        if grep -qw "$flag" /proc/cpuinfo; then echo "$flag yes"; else echo "$flag no"; fi
    done
    ;;
deploy)
    systemctl show planner-deploy.service \
        -p Result -p ExecMainStatus -p ExecMainStartTimestamp -p ExecMainExitTimestamp
    echo
    # Only what the deploy printed, not systemd's start and stop lines each minute.
    timeout 30 journalctl _SYSTEMD_UNIT=planner-deploy.service \
        --no-pager -n 300 -o short-iso 2>&1 | redact
    ;;
errors)
    for c in "${CONTAINERS[@]}"; do
        echo "=== $c ==="
        timeout 30 docker logs --timestamps --since 24h "$c" 2>&1 |
            grep -iE 'error|warn|fatal|panic|illegal' | tail -n 60 | redact
    done
    ;;
backend)  logs compose-backend-1 ;;
frontend) logs compose-frontend-1 ;;
db)       logs compose-db-1 ;;
whisper)  logs compose-whisper-1 ;;
ollama)   logs planner-ollama ;;
*)
    echo "Unknown check." >&2
    exit 2
    ;;
esac
CHECK_EOF
    chown root:root "$CHECK"
    chmod 755 "$CHECK"
}

# The second gate. sudo allows each check spelled out in full and nothing else.
# The file is validated first, because a broken one would stop sudo for everyone.
write_sudoers() {
    local tmp c rules=""
    for c in $CHECKS; do
        rules+="${rules:+, }$CHECK $c"
    done
    tmp=$(mktemp)
    echo "$LOGIN ALL=(root) NOPASSWD: $rules" > "$tmp"
    if ! visudo -cf "$tmp" > /dev/null; then
        rm -f "$tmp"
        fail "the sudo rule didn't pass its check, so it was not installed."
    fi
    install -o root -g root -m 440 "$tmp" "$SUDOERS"
    rm -f "$tmp"
}

# Reports SSH settings that would refuse the login. Changes nothing.
check_sshd() {
    local conf
    if ! conf=$(sshd -T -C "user=$LOGIN,host=localhost,addr=127.0.0.1" 2> /dev/null); then
        echo "NOTE: couldn't read the SSH settings. If the login is refused, check AllowUsers."
        return
    fi
    if grep -qE '^(allowusers|allowgroups) ' <<< "$conf"; then
        echo "NOTE: SSH here only accepts listed users, and that list was not changed:"
        grep -E '^(allowusers|allowgroups) ' <<< "$conf"
    fi
    if ! grep -q '^pubkeyauthentication yes' <<< "$conf"; then
        echo "NOTE: SSH here has key logins turned off."
    fi
    if ! grep -qE '^authorizedkeysfile .*\.ssh/authorized_keys( |$)' <<< "$conf"; then
        echo "NOTE: SSH here reads keys from somewhere other than .ssh/authorized_keys."
    fi
}

install_login() {
    local key="$1" type blob
    [[ "$key" != *"PRIVATE KEY"* ]] || fail "that is the private key. Use the .pub file."
    [[ "$key" =~ ^(ssh-ed25519)\ ([A-Za-z0-9+/=]+)(\ [^$'\n']*)?$ ]] ||
        fail "expected one line starting with 'ssh-ed25519', from the .pub file."
    type="${BASH_REMATCH[1]}"
    blob="${BASH_REMATCH[2]}"
    ssh-keygen -lf /dev/stdin <<< "$type $blob" > /dev/null 2>&1 || fail "that key isn't valid."

    if getent passwd "$LOGIN" > /dev/null; then
        require_own_login
    else
        # '*' means no password can ever match, without marking the account locked.
        useradd --system --user-group --no-create-home --home-dir "$LOGIN_HOME" \
            --shell /bin/sh --password '*' "$LOGIN"
    fi

    write_gate
    write_check
    write_sudoers

    # Owned by root, so the login can't change its own key or its limits. The key
    # goes in last: until then nothing can log in.
    install -d -o root -g root -m 755 "$LOGIN_HOME" "$LOGIN_HOME/.ssh"
    echo "restrict,command=\"$GATE\" $type $blob $LOGIN" > "$LOGIN_HOME/.ssh/authorized_keys"
    chown root:root "$LOGIN_HOME/.ssh/authorized_keys"
    chmod 644 "$LOGIN_HOME/.ssh/authorized_keys"

    echo "=== Testing the login's checks ==="
    runuser -u "$LOGIN" -- env SSH_ORIGINAL_COMMAND=status "$GATE" ||
        fail "the login was made, but its 'status' check failed."
    if runuser -u "$LOGIN" -- env SSH_ORIGINAL_COMMAND=id "$GATE" > /dev/null 2>&1; then
        remove_login
        fail "the login ran a command that isn't on its list, so it was removed."
    fi

    echo
    check_sshd
    echo "=== Installed. Checks: $CHECKS ==="
    if [ -f /etc/ssh/ssh_host_ed25519_key.pub ]; then
        echo "Server fingerprint: $(ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub | cut -d' ' -f2)"
    fi
}

remove_login() {
    if getent passwd "$LOGIN" > /dev/null; then
        require_own_login
    fi
    rm -f "$LOGIN_HOME/.ssh/authorized_keys" "$SUDOERS" "$GATE" "$CHECK"
    if getent passwd "$LOGIN" > /dev/null; then
        pkill -KILL -u "$LOGIN" || true
        userdel --force "$LOGIN"
    fi
    if [ -d "$LOGIN_HOME" ]; then
        rm -rf "$LOGIN_HOME"
    fi
    echo "=== Removed the $LOGIN login ==="
}

[ "$(id -u)" -eq 0 ] || fail "run this with sudo."

case "${1:-}" in
install)
    [ $# -eq 2 ] || fail "usage: sudo bash $0 install 'ssh-ed25519 AAAA...'"
    install_login "$2"
    ;;
remove)
    remove_login
    ;;
*)
    fail "usage: sudo bash $0 install 'ssh-ed25519 AAAA...' | remove"
    ;;
esac
