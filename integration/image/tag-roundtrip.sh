#!/usr/bin/env bash

set -euo pipefail

umask 077

ROOT_DIR="$(
    cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
    pwd
)"

cd "$ROOT_DIR"

HOST="unix:///run/user/$(id -u)/podman/podman.sock"

if [[ "$(id -u)" -eq 0 ]]; then
    HOST="unix:///run/podman/podman.sock"
fi

for executable in go podman jq mktemp sort diff grep; do
    command -v "$executable" >/dev/null
done

[[ -S "${HOST#unix://}" ]]

if [[ -n "${CONTAINER_HOST:-}" && "$CONTAINER_HOST" != "$HOST" ]]; then
    printf 'Refusing a non-local Podman endpoint.\n' >&2
    exit 1
fi

WORK_DIR="$(mktemp -d /tmp/podkit-tag-roundtrip.XXXXXXXX)"
NONCE="$(cat /proc/sys/kernel/random/uuid)"

REPOSITORY="localhost/podkit-tag-roundtrip-${NONCE}"
SOURCE="${REPOSITORY}:source"
STABLE="${REPOSITORY}:stable"
LATEST="${REPOSITORY}:latest"
MISSING="${REPOSITORY}:missing"

COMPLETED=false

cleanup() {
    local status=$?

    trap - EXIT

    if [[ "$status" -ne 0 || "$COMPLETED" != true ||
          "${PODKIT_KEEP_EVIDENCE:-0}" == 1 ]]; then
        printf 'Diagnostic workspace: %s\n' "$WORK_DIR"
        printf 'Fixture repository: %s\n' "$REPOSITORY"
        exit "$status"
    fi

    if [[ "$WORK_DIR" =~ ^/tmp/podkit-tag-roundtrip\.[a-zA-Z0-9]{8}$ &&
          -d "$WORK_DIR" && ! -L "$WORK_DIR" && -O "$WORK_DIR" ]]; then
        rm -r -- "$WORK_DIR"
    else
        printf 'Unsafe workspace cleanup refused.\n' >&2
        exit 1
    fi
}

trap cleanup EXIT

sdk() {
    env -u PODMAN_API_VERSION \
        -u CONTAINER_CONNECTION \
        CONTAINER_HOST="$HOST" \
        "$@"
}

snapshot_images() {
    podman --remote=false images \
        --all --no-trunc --format json |
        jq -S 'sort_by(.Id, .Repository, .Tag)'
}

assert_absent() {
    local reference="$1"
    local status=0

    podman --remote=false image exists "$reference" ||
        status=$?

    test "$status" -eq 1
}

assert_tags() {
    local expected

    expected="$(
        printf '%s\n' "$@" |
            jq -Rsc 'split("\n") | map(select(length > 0)) | sort'
    )"

    podman --remote=false image inspect "$IMAGE_ID" \
        > "$WORK_DIR/inspect.json"

    jq -e \
        --arg id "$IMAGE_ID" \
        --arg nonce "$NONCE" \
        --argjson expected "$expected" '
        type == "array" and
        length == 1 and
        (
            .[0] |
            (.Id | sub("^sha256:"; "")) == $id and
            .Labels["io.podkit.integration.nonce"] == $nonce and
            (.Parent // "") == "" and
            ((.RepoTags // []) | sort) == $expected
        )
    ' "$WORK_DIR/inspect.json" >/dev/null
}

assert_protected_images() {
    snapshot_images > "$WORK_DIR/current-images.json"

    jq -S --arg id "$IMAGE_ID" '
        map(select((.Id | sub("^sha256:"; "")) != $id))
    ' "$WORK_DIR/current-images.json" \
        > "$WORK_DIR/protected-images.json"

    diff -u \
        "$WORK_DIR/baseline-images.json" \
        "$WORK_DIR/protected-images.json"
}

assert_missing_error() {
    local operation="$1"
    local status=0

    sdk "$WORK_DIR/bin/$operation" \
        "$MISSING" "$REPOSITORY" missing \
        > "$WORK_DIR/${operation}-missing.stdout" \
        2> "$WORK_DIR/${operation}-missing.stderr" ||
        status=$?

    test "$status" -eq 125

    grep -F 'status 404:' \
        "$WORK_DIR/${operation}-missing.stderr" >/dev/null
}

printf 'Workspace: %s\n' "$WORK_DIR"
printf 'Repository: %s\n' "$REPOSITORY"

snapshot_images > "$WORK_DIR/baseline-images.json"

for reference in "$SOURCE" "$STABLE" "$LATEST" "$MISSING"; do
    assert_absent "$reference"
done

mkdir -p "$WORK_DIR/context" "$WORK_DIR/bin"

printf '%s\n' "$NONCE" > "$WORK_DIR/context/payload.txt"

cat > "$WORK_DIR/context/Containerfile" <<'CONTAINERFILE'
FROM scratch
COPY payload.txt /payload.txt
CONTAINERFILE

go build -o "$WORK_DIR/bin/image-tag" ./examples/image-tag
go build -o "$WORK_DIR/bin/image-untag" ./examples/image-untag

podman --remote=false build \
    --pull=never \
    --layers=false \
    --label "io.podkit.integration.nonce=$NONCE" \
    --tag "$SOURCE" \
    "$WORK_DIR/context"

IMAGE_ID="$(
    podman --remote=false image inspect "$SOURCE" \
        --format '{{.Id}}' |
        sed 's/^sha256://'
)"

[[ "$IMAGE_ID" =~ ^[0-9a-f]{64}$ ]]

assert_tags "$SOURCE"
assert_protected_images

sdk "$WORK_DIR/bin/image-tag" \
    "$SOURCE" "$REPOSITORY" stable

sdk "$WORK_DIR/bin/image-tag" \
    "$IMAGE_ID" "$REPOSITORY"

assert_tags "$SOURCE" "$STABLE" "$LATEST"
assert_protected_images

echo "PASS: Native image tagging by name and ID"

assert_missing_error image-tag
assert_missing_error image-untag

assert_tags "$SOURCE" "$STABLE" "$LATEST"

echo "PASS: Missing image error responses"

sdk "$WORK_DIR/bin/image-untag" \
    "$SOURCE" "$REPOSITORY" stable

assert_absent "$STABLE"
assert_tags "$SOURCE" "$LATEST"

echo "PASS: Explicit tag removal"

sdk "$WORK_DIR/bin/image-untag" \
    "$IMAGE_ID" "$REPOSITORY"

assert_absent "$LATEST"
assert_tags "$SOURCE"

echo "PASS: Default tag removal"

sdk "$WORK_DIR/bin/image-tag" \
    "$IMAGE_ID" "$REPOSITORY" stable

sdk "$WORK_DIR/bin/image-tag" \
    "$IMAGE_ID" "$REPOSITORY"

assert_tags "$SOURCE" "$STABLE" "$LATEST"
assert_protected_images

sdk "$WORK_DIR/bin/image-untag" -all "$IMAGE_ID"

assert_tags
assert_protected_images

for reference in "$SOURCE" "$STABLE" "$LATEST"; do
    assert_absent "$reference"
done

podman --remote=false image exists "$IMAGE_ID"

echo "PASS: Explicit removal of all tags"
echo "PASS: Untagged image identity preserved"

podman --remote=false image rm --no-prune "$IMAGE_ID"

assert_absent "$IMAGE_ID"

snapshot_images > "$WORK_DIR/final-images.json"

diff -u \
    "$WORK_DIR/baseline-images.json" \
    "$WORK_DIR/final-images.json"

echo "PASS: Original image inventory restored"
echo "PASS: Native image tagging and untagging roundtrip"

COMPLETED=true
