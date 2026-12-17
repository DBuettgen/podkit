#!/usr/bin/env bash

set -euo pipefail

umask 077

cd "$(dirname "${BASH_SOURCE[0]}")/../.."

WORK_DIR="$(mktemp -d /tmp/podkit-prune-roundtrip.XXXXXXXX)"
HOST="unix://${WORK_DIR}/podman.sock"
SERVICE_PID=""
NONCE="$(cat /proc/sys/kernel/random/uuid)"
PREFIX="localhost/podkit-prune-${NONCE}"

cleanup() {
    local status=$?

    trap - EXIT

    if [[ -n "$SERVICE_PID" ]]; then
        kill "$SERVICE_PID" 2>/dev/null || true
        wait "$SERVICE_PID" 2>/dev/null || true
    fi

    printf 'Diagnostic workspace: %s\n' "$WORK_DIR"

    exit "$status"
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

echo "Workspace: $WORK_DIR"

mkdir -p \
    "$WORK_DIR/graphroot" \
    "$WORK_DIR/runroot" \
    "$WORK_DIR/libpod-tmp" \
    "$WORK_DIR/volumes" \
    "$WORK_DIR/networks" \
    "$WORK_DIR/bin"

cat > "$WORK_DIR/storage.conf" <<CONFIG
[storage]
driver = "vfs"
graphroot = "$WORK_DIR/graphroot"
runroot = "$WORK_DIR/runroot"
CONFIG

ISOLATED=(
    env
    -u CONTAINER_HOST
    -u CONTAINER_CONNECTION
    -u STORAGE_DRIVER
    -u STORAGE_OPTS
    "CONTAINERS_STORAGE_CONF=$WORK_DIR/storage.conf"
    podman
    --remote=false
    --root "$WORK_DIR/graphroot"
    --runroot "$WORK_DIR/runroot"
    --storage-driver vfs
    --tmpdir "$WORK_DIR/libpod-tmp"
    --volumepath "$WORK_DIR/volumes"
    --network-config-dir "$WORK_DIR/networks"
    --events-backend=file
)

REMOTE=(
    env
    -u CONTAINER_HOST
    -u CONTAINER_CONNECTION
    -u PODMAN_API_VERSION
    podman
    --remote
    --url "$HOST"
)

snapshot_normal() {
    local directory="$1"

    mkdir -p "$directory"

    podman --remote=false images --all --no-trunc --format json |
        jq -S 'sort_by(.Id, .Repository, .Tag)' \
        > "$directory/images.json"

    podman --remote=false ps --all --no-trunc --format json |
        jq -S 'map(del(.Status)) | sort_by(.Id)' \
        > "$directory/containers.json"

    podman --remote=false volume ls --format json |
        jq -S 'sort_by(.Name)' \
        > "$directory/volumes.json"
}

assert_store() {
    jq -e \
        --arg graph "$WORK_DIR/graphroot" \
        --arg run "$WORK_DIR/runroot" \
        --arg volumes "$WORK_DIR/volumes" '
        .store.graphRoot == $graph and
        .store.runRoot == $run and
        .store.graphDriverName == "vfs" and
        .store.graphOptions == {} and
        .store.volumePath == $volumes
    ' "$1"
}

assert_inventory() {
    local directory="$1"
    shift

    mkdir -p "$directory"

    if (( $# > 0 )); then
        printf '%s\n' "$@" | sort \
            > "$directory/expected.txt"
    else
        : > "$directory/expected.txt"
    fi

    "${REMOTE[@]}" images --all --no-trunc --format json |
        jq -r '.[].Id | sub("^sha256:"; "")' |
        sort -u > "$directory/actual.txt"

    diff -u "$directory/expected.txt" "$directory/actual.txt"
}

assert_report() {
    local report="$1"
    shift

    jq -e '
        type == "array" and
        all(.[];
            (.Id | type == "string") and
            ((.Err // "") == "")
        )
    ' "$report"

    diff -u \
        <(printf '%s\n' "$@" | sort) \
        <(jq -r '.[].Id | sub("^sha256:"; "")' "$report" | sort)
}

prune() {
    local name="$1"
    shift

    "${REMOTE[@]}" info --format json \
        > "$WORK_DIR/${name}-store.json"

    assert_store "$WORK_DIR/${name}-store.json"

    "$WORK_DIR/bin/image-prune" \
        -host "$HOST" \
        -confirm \
        "$@" \
        > "$WORK_DIR/${name}.json"

    cat "$WORK_DIR/${name}.json"
}

snapshot_normal "$WORK_DIR/baseline"

"${ISOLATED[@]}" info --format json \
    > "$WORK_DIR/local-info.json"

assert_store "$WORK_DIR/local-info.json"

"${ISOLATED[@]}" system service --time=0 "$HOST" \
    > "$WORK_DIR/service.stdout" \
    2> "$WORK_DIR/service.stderr" &

SERVICE_PID=$!

for ((attempt=1; attempt<=30; attempt++)); do
    if curl --silent --fail --max-time 1 \
        --unix-socket "$WORK_DIR/podman.sock" \
        http://localhost/_ping >/dev/null
    then
        break
    fi

    sleep 1
done

test -S "$WORK_DIR/podman.sock"
test ! -L "$WORK_DIR/podman.sock"
test -O "$WORK_DIR/podman.sock"

"${REMOTE[@]}" info --format json \
    > "$WORK_DIR/remote-info.json"

assert_store "$WORK_DIR/remote-info.json"

assert_inventory "$WORK_DIR/initial"

"${REMOTE[@]}" ps --all --format json |
    jq -e 'length == 0'

"${REMOTE[@]}" volume ls --format json |
    jq -e 'length == 0'

echo "PASS: Isolated API service verified"

go build \
    -o "$WORK_DIR/bin/image-prune" \
    ./examples/image-prune

build_fixture() {
    local name="$1"
    local group="$2"
    local context_dir="$WORK_DIR/build-$name"

    mkdir -p "$context_dir"

    printf '%s:%s\n' "$NONCE" "$name" \
        > "$context_dir/payload.txt"

    cat > "$context_dir/Containerfile" <<CONTAINERFILE
FROM scratch
COPY payload.txt /payload.txt
LABEL io.podkit.integration.nonce="$NONCE"
LABEL io.podkit.integration.prune="$group"
CONTAINERFILE

    "${ISOLATED[@]}" build \
        --pull=never \
        --network=none \
        --layers=false \
        --no-cache \
        --iidfile "$WORK_DIR/${name}.id" \
        --tag "${PREFIX}:${name}" \
        "$context_dir"
}

build_fixture target-dangling target
build_fixture target-tagged target
build_fixture target-used target
build_fixture other-dangling other
build_fixture other-tagged other

TARGET_DANGLING="$(sed 's/^sha256://' "$WORK_DIR/target-dangling.id")"
TARGET_TAGGED="$(sed 's/^sha256://' "$WORK_DIR/target-tagged.id")"
TARGET_USED="$(sed 's/^sha256://' "$WORK_DIR/target-used.id")"
OTHER_DANGLING="$(sed 's/^sha256://' "$WORK_DIR/other-dangling.id")"
OTHER_TAGGED="$(sed 's/^sha256://' "$WORK_DIR/other-tagged.id")"

"${ISOLATED[@]}" image untag "$TARGET_DANGLING"
"${ISOLATED[@]}" image untag "$OTHER_DANGLING"

CONTAINER_ID="$(
    "${ISOLATED[@]}" create \
        --pull=never \
        --network=none \
        --name "podkit-prune-${NONCE}" \
        "${PREFIX}:target-used" \
        /payload.txt
)"

assert_inventory "$WORK_DIR/fixtures" \
    "$TARGET_DANGLING" \
    "$TARGET_TAGGED" \
    "$TARGET_USED" \
    "$OTHER_DANGLING" \
    "$OTHER_TAGGED"

echo "PASS: Five isolated image fixtures created"

echo
echo "=== Filtered default pruning ==="

prune default \
    -filter label=io.podkit.integration.prune=target

assert_report "$WORK_DIR/default.json" \
    "$TARGET_DANGLING"

assert_inventory "$WORK_DIR/after-default" \
    "$TARGET_TAGGED" \
    "$TARGET_USED" \
    "$OTHER_DANGLING" \
    "$OTHER_TAGGED"

echo "PASS: Only matching dangling image removed"

echo
echo "=== Filtered all-image pruning ==="

prune filtered-all \
    -all=true \
    -filter label=io.podkit.integration.prune=target

assert_report "$WORK_DIR/filtered-all.json" \
    "$TARGET_TAGGED"

assert_inventory "$WORK_DIR/after-filtered-all" \
    "$TARGET_USED" \
    "$OTHER_DANGLING" \
    "$OTHER_TAGGED"

echo "PASS: Only matching unused tagged image removed"

echo
echo "=== Unfiltered isolated pruning ==="

prune unfiltered-all -all=true

assert_report "$WORK_DIR/unfiltered-all.json" \
    "$OTHER_DANGLING" \
    "$OTHER_TAGGED"

assert_inventory "$WORK_DIR/after-unfiltered-all" \
    "$TARGET_USED"

"${REMOTE[@]}" container exists "$CONTAINER_ID"

echo "PASS: All remaining unused images removed"
echo "PASS: Container-dependent image preserved"

"${ISOLATED[@]}" rm "$CONTAINER_ID"
"${ISOLATED[@]}" image rm --no-prune "$TARGET_USED"

assert_inventory "$WORK_DIR/final"

"${REMOTE[@]}" ps --all --format json |
    jq -e 'length == 0'

"${REMOTE[@]}" volume ls --format json |
    jq -e 'length == 0'

echo "PASS: Isolated resource inventory restored"

snapshot_normal "$WORK_DIR/after"

diff -ru "$WORK_DIR/baseline" "$WORK_DIR/after"

echo "PASS: Original Podman resource inventory unchanged"
echo "PASS: Native image pruning roundtrip"
