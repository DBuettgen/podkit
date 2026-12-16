#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd -- "$SCRIPT_DIR/../.." && pwd)"

REGISTRY_ADDRESS="127.0.0.1:5000"
REGISTRY_NAME="podkit-test-registry"

export REGISTRY_USERNAME="podkit"
export REGISTRY_PASSWORD="podkit-integration-test"
export REGISTRY_SERVER="$REGISTRY_ADDRESS"

BASE_IMAGE="docker.io/library/busybox:1.37"

WORK_DIR=""
SOURCE_IMAGE=""
DESTINATION_IMAGE=""
ORIGINAL_ID=""

log() {
    printf '\n==> %s\n' "$*"
}

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    exit 1
}

assert_equal() {
    local expected="$1"
    local actual="$2"
    local description="$3"

    if [[ "$expected" != "$actual" ]]; then
        printf 'FAIL: %s\n' "$description" >&2
        printf 'Expected: %s\n' "$expected" >&2
        printf 'Actual:   %s\n' "$actual" >&2
        exit 1
    fi

    printf 'PASS: %s\n' "$description"
}

cleanup() {
    local status=$?

    trap - EXIT

    if [[ -n "$DESTINATION_IMAGE" ]]; then
        if podman image exists "$DESTINATION_IMAGE"; then
            podman image rm "$DESTINATION_IMAGE" \
                >/dev/null 2>&1 || true
        fi
    fi

    if [[ -n "$SOURCE_IMAGE" ]]; then
        if podman image exists "$SOURCE_IMAGE"; then
            podman image rm "$SOURCE_IMAGE" \
                >/dev/null 2>&1 || true
        fi
    fi

    if [[ -n "$WORK_DIR" ]]; then
        rm -rf -- "$WORK_DIR"
    fi

    exit "$status"
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

log "Checking requirements"

for command in podman go curl awk mktemp; do
    command -v "$command" >/dev/null 2>&1 \
        || fail "Required command not found: $command"
done

podman container exists "$REGISTRY_NAME" \
    || fail "Registry container does not exist"

REGISTRY_OWNER="$(podman inspect \
    --format '{{ index .Config.Labels "io.podkit.integration.registry" }}' \
    "$REGISTRY_NAME")"

assert_equal \
    "true" \
    "$REGISTRY_OWNER" \
    "Registry ownership"

curl -fsS \
    --max-time 5 \
    --user "$REGISTRY_USERNAME:$REGISTRY_PASSWORD" \
    "http://$REGISTRY_ADDRESS/v2/" \
    >/dev/null \
    || fail "Authenticated registry is unavailable"

podman image exists "$BASE_IMAGE" \
    || fail "Required base image is missing: $BASE_IMAGE"

log "Preparing isolated integration environment"

umask 077

WORK_DIR="$(mktemp -d)"
RUN_ID="$(basename "$WORK_DIR")"
RUN_ID="${RUN_ID//./-}"

SOURCE_IMAGE="localhost/podkit-roundtrip:$RUN_ID"

DESTINATION_IMAGE="$REGISTRY_ADDRESS/podkit/roundtrip:$RUN_ID"

PAYLOAD="podkit-roundtrip-$RUN_ID"

PUSH_BIN="$WORK_DIR/image-push"
PULL_BIN="$WORK_DIR/image-pull"
EXISTS_BIN="$WORK_DIR/image-exists"

printf 'Source:      %s\n' "$SOURCE_IMAGE"
printf 'Destination: %s\n' "$DESTINATION_IMAGE"
printf 'Payload:     %s\n' "$PAYLOAD"

log "Building Podkit examples"

cd "$PROJECT_DIR"

go build -o "$PUSH_BIN" ./examples/image-push
go build -o "$PULL_BIN" ./examples/image-pull
go build -o "$EXISTS_BIN" ./examples/image-exists

log "Creating isolated test image"

mkdir -p "$WORK_DIR/context"

printf '%s\n' "$PAYLOAD" \
    > "$WORK_DIR/context/payload.txt"

cat > "$WORK_DIR/context/Containerfile" <<EOF
FROM $BASE_IMAGE
LABEL io.podkit.integration.roundtrip="$RUN_ID"
COPY payload.txt /podkit-roundtrip.txt
CMD ["cat", "/podkit-roundtrip.txt"]
EOF

podman build \
    --pull=never \
    --no-cache \
    --tag "$SOURCE_IMAGE" \
    --file "$WORK_DIR/context/Containerfile" \
    "$WORK_DIR/context"

log "Capturing original image metadata"

ORIGINAL_ID="$(podman image inspect \
    --format '{{.Id}}' \
    "$SOURCE_IMAGE")"

ORIGINAL_ROOTFS="$(podman image inspect \
    --format '{{json .RootFS.Layers}}' \
    "$SOURCE_IMAGE")"

ORIGINAL_CONFIG="$(podman image inspect \
    --format '{{json .Config}}' \
    "$SOURCE_IMAGE")"

ORIGINAL_ARCH="$(podman image inspect \
    --format '{{.Architecture}}' \
    "$SOURCE_IMAGE")"

ORIGINAL_OS="$(podman image inspect \
    --format '{{.Os}}' \
    "$SOURCE_IMAGE")"

ORIGINAL_OUTPUT="$(podman run \
    --rm \
    --pull=never \
    --network=none \
    "$SOURCE_IMAGE")"

printf 'Original image ID: %s\n' "$ORIGINAL_ID"
printf 'Original RootFS:   %s\n' "$ORIGINAL_ROOTFS"

assert_equal \
    "$PAYLOAD" \
    "$ORIGINAL_OUTPUT" \
    "Original image runtime payload"

"$EXISTS_BIN" "$SOURCE_IMAGE"

log "Pushing image using Podkit"

PUSH_DIGEST="$("$PUSH_BIN" \
    --format oci \
    --compression-format gzip \
    --force-compression-format=true \
    --tls-verify=false \
    --retry 0 \
    --timeout 60s \
    "$SOURCE_IMAGE" \
    "$DESTINATION_IMAGE")"

[[ "$PUSH_DIGEST" =~ ^sha256:[0-9a-f]{64}$ ]] \
    || fail "Invalid push manifest digest"

printf 'Push manifest digest: %s\n' "$PUSH_DIGEST"

log "Verifying registry manifest"

REGISTRY_DIGEST="$(curl -fsSI \
    --max-time 10 \
    --user "$REGISTRY_USERNAME:$REGISTRY_PASSWORD" \
    --header "Accept: application/vnd.oci.image.manifest.v1+json" \
    "http://$REGISTRY_ADDRESS/v2/podkit/roundtrip/manifests/$RUN_ID" \
    | awk 'tolower($1) == "docker-content-digest:" {
        gsub(/\r/, "", $2)
        print $2
    }')"

assert_equal \
    "$PUSH_DIGEST" \
    "$REGISTRY_DIGEST" \
    "Registry manifest digest"

log "Removing original local test image"

podman image rm "$SOURCE_IMAGE"

if podman image exists "$ORIGINAL_ID"; then
    fail "Original image ID still exists locally"
else
    status=$?

    [[ "$status" -eq 1 ]] \
        || fail "Unexpected Podman image exists status: $status"
fi

printf 'PASS: Original image ID is absent locally\n'

if "$EXISTS_BIN" "$DESTINATION_IMAGE"; then
    fail "Destination image already exists locally"
else
    status=$?

    [[ "$status" -eq 1 ]] \
        || fail "Unexpected Podkit image exists status: $status"
fi

printf 'PASS: Destination image is absent locally\n'

log "Verifying unauthenticated pull rejection"

if env \
    -u REGISTRY_USERNAME \
    -u REGISTRY_PASSWORD \
    -u REGISTRY_SERVER \
    "$PULL_BIN" \
    --policy always \
    --tls-verify=false \
    --retry 0 \
    --timeout 30s \
    "$DESTINATION_IMAGE"; then

    fail "Unauthenticated pull unexpectedly succeeded"
else
    status=$?

    [[ "$status" -eq 125 ]] \
        || fail "Unexpected unauthenticated pull status: $status"
fi

printf 'PASS: Unauthenticated pull rejected\n'

log "Verifying invalid credentials rejection"

if REGISTRY_PASSWORD="invalid-password" \
    "$PULL_BIN" \
    --policy always \
    --tls-verify=false \
    --retry 0 \
    --timeout 30s \
    "$DESTINATION_IMAGE"; then

    fail "Pull with invalid credentials unexpectedly succeeded"
else
    status=$?

    [[ "$status" -eq 125 ]] \
        || fail "Unexpected invalid credentials status: $status"
fi

printf 'PASS: Invalid credentials rejected\n'

log "Pulling image using Podkit"

PULLED_ID="$("$PULL_BIN" \
    --policy always \
    --tls-verify=false \
    --retry 0 \
    --timeout 60s \
    "$DESTINATION_IMAGE")"

assert_equal \
    "$ORIGINAL_ID" \
    "${PULLED_ID#sha256:}" \
    "Pulled image ID"

log "Verifying restored image"

"$EXISTS_BIN" "$DESTINATION_IMAGE"

RESTORED_ID="$(podman image inspect \
    --format '{{.Id}}' \
    "$DESTINATION_IMAGE")"

RESTORED_ROOTFS="$(podman image inspect \
    --format '{{json .RootFS.Layers}}' \
    "$DESTINATION_IMAGE")"

RESTORED_CONFIG="$(podman image inspect \
    --format '{{json .Config}}' \
    "$DESTINATION_IMAGE")"

RESTORED_ARCH="$(podman image inspect \
    --format '{{.Architecture}}' \
    "$DESTINATION_IMAGE")"

RESTORED_OS="$(podman image inspect \
    --format '{{.Os}}' \
    "$DESTINATION_IMAGE")"

RESTORED_DIGEST="$(podman image inspect \
    --format '{{.Digest}}' \
    "$DESTINATION_IMAGE")"

assert_equal \
    "$ORIGINAL_ID" \
    "$RESTORED_ID" \
    "Restored image ID"

assert_equal \
    "$ORIGINAL_ROOTFS" \
    "$RESTORED_ROOTFS" \
    "Root filesystem layers"

assert_equal \
    "$ORIGINAL_CONFIG" \
    "$RESTORED_CONFIG" \
    "Image configuration"

assert_equal \
    "$ORIGINAL_ARCH" \
    "$RESTORED_ARCH" \
    "Image architecture"

assert_equal \
    "$ORIGINAL_OS" \
    "$RESTORED_OS" \
    "Image operating system"

assert_equal \
    "$PUSH_DIGEST" \
    "$RESTORED_DIGEST" \
    "Restored manifest digest"

log "Verifying restored image runtime"

RESTORED_OUTPUT="$(podman run \
    --rm \
    --pull=never \
    --network=none \
    "$DESTINATION_IMAGE")"

assert_equal \
    "$ORIGINAL_OUTPUT" \
    "$RESTORED_OUTPUT" \
    "Runtime output"

assert_equal \
    "$PAYLOAD" \
    "$RESTORED_OUTPUT" \
    "Restored filesystem payload"

log "Round trip completed successfully"

printf 'Image ID:        %s\n' "$RESTORED_ID"
printf 'Manifest digest: %s\n' "$PUSH_DIGEST"
printf 'Registry:        %s\n' "$REGISTRY_ADDRESS"
printf 'Architecture:    %s\n' "$RESTORED_ARCH"
printf 'OS:              %s\n' "$RESTORED_OS"
printf 'Runtime payload: %s\n' "$RESTORED_OUTPUT"

printf '\nPASS: Authenticated Push/Pull Round Trip\n'