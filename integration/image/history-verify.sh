#!/usr/bin/env bash

set -euo pipefail

umask 077

cd "$(dirname "${BASH_SOURCE[0]}")/../.."

WORK_DIR="$(mktemp -d /tmp/podkit-history.XXXXXXXX)"
SOCKET="/run/user/$(id -u)/podman/podman.sock"
HOST="unix://${SOCKET}"

cleanup() {
    local status=$?

    trap - EXIT

    if [[ "$status" -ne 0 || "${PODKIT_KEEP_EVIDENCE:-0}" == "1" ]]; then
        printf 'Diagnostic workspace: %s\n' "$WORK_DIR"
    else
        [[ "$WORK_DIR" =~ ^/tmp/podkit-history\.[a-zA-Z0-9]{8}$ ]]
        [[ -d "$WORK_DIR" && ! -L "$WORK_DIR" && -O "$WORK_DIR" ]]
        rm -r -- "$WORK_DIR"
    fi

    exit "$status"
}

trap cleanup EXIT

echo "Workspace: $WORK_DIR"

test -S "$SOCKET"

go build -o "$WORK_DIR/image-history" \
    ./examples/image-history

sdk() {
    env -u PODMAN_API_VERSION \
        -u CONTAINER_CONNECTION \
        CONTAINER_HOST="$HOST" \
        "$WORK_DIR/image-history" "$@"
}

snapshot_images() {
    podman --remote=false images --all --no-trunc --format json |
        jq -S 'sort_by(.Id, .Repository, .Tag)'
}

snapshot_images > "$WORK_DIR/before.json"

for reference in \
    docker.io/library/busybox:1.37 \
    docker.io/library/nginx:alpine
do
    echo
    echo "=== History: $reference ==="

    podman --remote=false image exists "$reference"

    image_id="$(
        podman --remote=false image inspect \
            --format '{{.Id}}' "$reference"
    )"

    image_id="${image_id#sha256:}"

    directory="$WORK_DIR/$image_id"

    mkdir -p "$directory"

    sdk "$reference" \
        > "$directory/sdk-name.json" \
        2> "$directory/sdk-name.stderr"

    sdk "$image_id" \
        > "$directory/sdk-id.json" \
        2> "$directory/sdk-id.stderr"

    api_version="$(
        sed -n 's/^API version: //p' \
            "$directory/sdk-name.stderr"
    )"

    [[ "$api_version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]

    encoded_reference="$(
        jq -nr --arg reference "$reference" '$reference | @uri'
    )"

    curl \
        --silent \
        --show-error \
        --fail \
        --max-time 15 \
        --path-as-is \
        --unix-socket "$SOCKET" \
        "http://localhost/v${api_version}/libpod/images/${encoded_reference}/history" \
        > "$directory/native.json"

    jq -e 'type == "array" and length > 0' \
        "$directory/sdk-name.json"

    jq -S 'map({Id, Created, CreatedBy, Tags, Size, Comment})' \
        "$directory/native.json" \
        > "$directory/native-normalized.json"

    jq -S . "$directory/sdk-name.json" \
        > "$directory/sdk-name-normalized.json"

    jq -S . "$directory/sdk-id.json" \
        > "$directory/sdk-id-normalized.json"

    diff -u \
        "$directory/native-normalized.json" \
        "$directory/sdk-name-normalized.json"

    diff -u \
        "$directory/sdk-name-normalized.json" \
        "$directory/sdk-id-normalized.json"

    printf 'History entries: '
    jq length "$directory/sdk-name.json"

    echo "PASS: Native response equality"
    echo "PASS: Image name and ID equality"
done

missing="localhost/podkit-history-missing-$(cat /proc/sys/kernel/random/uuid):latest"

status=0

sdk "$missing" \
    > "$WORK_DIR/missing.stdout" \
    2> "$WORK_DIR/missing.stderr" ||
    status=$?

test "$status" -eq 125
test ! -s "$WORK_DIR/missing.stdout"

grep -F 'status 404:' "$WORK_DIR/missing.stderr"

echo "PASS: Missing image rejection"

snapshot_images > "$WORK_DIR/after.json"

diff -u \
    "$WORK_DIR/before.json" \
    "$WORK_DIR/after.json"

echo "PASS: Original image inventory unchanged"
echo "PASS: Native image history integration"
