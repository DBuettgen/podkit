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

for executable in go podman jq tar mktemp sort diff grep sed; do
    command -v "$executable" >/dev/null
done

[[ -S "${HOST#unix://}" ]]

if [[ -n "${CONTAINER_HOST:-}" && "$CONTAINER_HOST" != "$HOST" ]]; then
    printf 'Refusing a non-local Podman endpoint.\n' >&2
    exit 1
fi

WORK_DIR="$(mktemp -d /tmp/podkit-save-load.XXXXXXXX)"
NONCE="$(cat /proc/sys/kernel/random/uuid)"

REPOSITORY="localhost/podkit-save-load-${NONCE}"
FIRST_REF="${REPOSITORY}:first"
SECOND_REF="${REPOSITORY}:second"

COMPLETED=false

cleanup() {
    local status=$?

    trap - EXIT

    if [[ "$COMPLETED" != true && "$status" -eq 0 ]]; then
        status=1
    fi

    if [[ "$status" -ne 0 ||
          "${PODKIT_KEEP_EVIDENCE:-0}" == 1 ]]; then
        printf 'Diagnostic workspace: %s\n' "$WORK_DIR"
        printf 'Fixture repository: %s\n' "$REPOSITORY"
        exit "$status"
    fi

    if [[ "$WORK_DIR" =~ ^/tmp/podkit-save-load\.[a-zA-Z0-9]{8}$ &&
          -d "$WORK_DIR" && ! -L "$WORK_DIR" && -O "$WORK_DIR" ]]; then
        rm -r -- "$WORK_DIR"
    else
        printf 'Unsafe workspace cleanup refused.\n' >&2
        exit 1
    fi

    echo "PASS: Temporary workspace removed"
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

build_fixture() {
    local name="$1"
    local reference="$2"
    local directory="$WORK_DIR/context/$name"

    mkdir -p "$directory"

    printf '%s-%s\n' "$NONCE" "$name" \
        > "$directory/payload.txt"

    cat > "$directory/Containerfile" <<'CONTAINERFILE'
FROM scratch
COPY payload.txt /payload.txt
CONTAINERFILE

    podman --remote=false build \
        --pull=never \
        --layers=false \
        --label "io.podkit.integration.nonce=$NONCE" \
        --tag "$reference" \
        "$directory"
}

image_id() {
    podman --remote=false image inspect "$1" \
        --format '{{.Id}}' |
        sed 's/^sha256://'
}

assert_fixture() {
    local reference="$1"
    local id="$2"
    local evidence="$3"

    podman --remote=false image inspect "$reference" \
        > "$evidence"

    jq -e \
        --arg id "$id" \
        --arg nonce "$NONCE" \
        --arg reference "$reference" '
        type == "array" and
        length == 1 and
        (
            .[0] |
            (.Id | sub("^sha256:"; "")) == $id and
            .Labels["io.podkit.integration.nonce"] == $nonce and
            (.Parent // "") == "" and
            .RepoTags == [$reference]
        )
    ' "$evidence" >/dev/null
}

assert_protected_images() {
    snapshot_images > "$WORK_DIR/current-images.json"

    jq -S \
        --arg first "$FIRST_ID" \
        --arg second "$SECOND_ID" '
        map(
            select(
                (.Id | sub("^sha256:"; "")) != $first and
                (.Id | sub("^sha256:"; "")) != $second
            )
        )
    ' "$WORK_DIR/current-images.json" \
        > "$WORK_DIR/protected-images.json"

    diff -u \
        "$WORK_DIR/baseline-images.json" \
        "$WORK_DIR/protected-images.json"
}

normalize_identity() {
    jq -S '
        .[0] |
        {
            Id,
            Architecture,
            Os,
            OS,
            Config,
            RootFS,
            Labels,
            RepoTags: ((.RepoTags // []) | sort)
        }
    ' "$1"
}

verify_restored() {
    local name="$1"
    local reference="$2"
    local id="$3"
    local stage="$4"

    assert_fixture \
        "$reference" \
        "$id" \
        "$WORK_DIR/$stage-$name-inspect.json"

    normalize_identity \
        "$WORK_DIR/$stage-$name-inspect.json" \
        > "$WORK_DIR/$stage-$name-identity.json"

    diff -u \
        "$WORK_DIR/original-$name-identity.json" \
        "$WORK_DIR/$stage-$name-identity.json"
}

remove_owned() {
    local reference="$1"
    local id="$2"
    local stage="$3"

    assert_fixture \
        "$reference" \
        "$id" \
        "$WORK_DIR/remove-$stage-inspect.json"

    assert_protected_images

    podman --remote=false image rm \
        --no-prune \
        "$reference"

    assert_absent "$reference"
    assert_absent "$id"

    assert_protected_images
}

assert_names() {
    local report="$1"

    shift

    local expected

    expected="$(
        printf '%s\n' "$@" |
            jq -Rsc 'split("\n") | map(select(length > 0)) | sort'
    )"

    jq -e --argjson expected "$expected" '
        type == "object" and
        ((.Names // []) | sort) == $expected
    ' "$report"
}

printf 'Workspace: %s\n' "$WORK_DIR"
printf 'Repository: %s\n' "$REPOSITORY"

snapshot_images > "$WORK_DIR/baseline-images.json"

assert_absent "$FIRST_REF"
assert_absent "$SECOND_REF"

mkdir -p "$WORK_DIR/bin"

go build -o "$WORK_DIR/bin/image-save" ./examples/image-save
go build -o "$WORK_DIR/bin/image-load" ./examples/image-load

build_fixture first "$FIRST_REF"
build_fixture second "$SECOND_REF"

FIRST_ID="$(image_id "$FIRST_REF")"
SECOND_ID="$(image_id "$SECOND_REF")"

[[ "$FIRST_ID" =~ ^[0-9a-f]{64}$ ]]
[[ "$SECOND_ID" =~ ^[0-9a-f]{64}$ ]]

test "$FIRST_ID" != "$SECOND_ID"

jq -e \
    --arg first "$FIRST_ID" \
    --arg second "$SECOND_ID" '
    all(.[]; (.Id | sub("^sha256:"; "")) != $first and
             (.Id | sub("^sha256:"; "")) != $second)
' "$WORK_DIR/baseline-images.json" >/dev/null

assert_fixture \
    "$FIRST_REF" "$FIRST_ID" \
    "$WORK_DIR/original-first-inspect.json"

assert_fixture \
    "$SECOND_REF" "$SECOND_ID" \
    "$WORK_DIR/original-second-inspect.json"

normalize_identity "$WORK_DIR/original-first-inspect.json" \
    > "$WORK_DIR/original-first-identity.json"

normalize_identity "$WORK_DIR/original-second-inspect.json" \
    > "$WORK_DIR/original-second-identity.json"

assert_protected_images

echo "PASS: Owned image fixtures created"

sdk "$WORK_DIR/bin/image-save" \
    -format oci-archive "$FIRST_REF" \
    > "$WORK_DIR/first-oci.tar"

sdk "$WORK_DIR/bin/image-save" \
    -format docker-archive "$FIRST_REF" \
    > "$WORK_DIR/first-docker.tar"

sdk "$WORK_DIR/bin/image-save" \
    -format docker-archive "$FIRST_REF" "$SECOND_REF" \
    > "$WORK_DIR/multi.tar"

for archive in first-oci first-docker multi; do
    test -s "$WORK_DIR/$archive.tar"

    tar -tf "$WORK_DIR/$archive.tar" \
        > "$WORK_DIR/$archive.entries.txt"
done

assert_protected_images

echo "PASS: Single-image and multi-image archives created"

remove_owned "$FIRST_REF" "$FIRST_ID" before-oci

sdk "$WORK_DIR/bin/image-load" "$WORK_DIR/first-oci.tar" \
    > "$WORK_DIR/load-oci.json"

assert_names "$WORK_DIR/load-oci.json" "$FIRST_REF"

verify_restored first "$FIRST_REF" "$FIRST_ID" oci

assert_protected_images

echo "PASS: OCI archive restored with original image identity"

remove_owned "$FIRST_REF" "$FIRST_ID" before-docker

sdk "$WORK_DIR/bin/image-load" - \
    < "$WORK_DIR/first-docker.tar" \
    > "$WORK_DIR/load-docker.json"

assert_names "$WORK_DIR/load-docker.json" "$FIRST_REF"

verify_restored first "$FIRST_REF" "$FIRST_ID" docker

assert_protected_images

echo "PASS: Docker archive restored from stdin"

remove_owned "$FIRST_REF" "$FIRST_ID" before-multi-first
remove_owned "$SECOND_REF" "$SECOND_ID" before-multi-second

snapshot_images > "$WORK_DIR/before-multi-images.json"

diff -u \
    "$WORK_DIR/baseline-images.json" \
    "$WORK_DIR/before-multi-images.json"

sdk "$WORK_DIR/bin/image-load" "$WORK_DIR/multi.tar" \
    > "$WORK_DIR/load-multi.json"

assert_names \
    "$WORK_DIR/load-multi.json" \
    "$FIRST_REF" "$SECOND_REF"

verify_restored first "$FIRST_REF" "$FIRST_ID" multi
verify_restored second "$SECOND_REF" "$SECOND_ID" multi

assert_protected_images

echo "PASS: Multi-image archive restored"

remove_owned "$FIRST_REF" "$FIRST_ID" final-first
remove_owned "$SECOND_REF" "$SECOND_ID" final-second

printf 'invalid image archive\n' > "$WORK_DIR/invalid.tar"

status=0

sdk "$WORK_DIR/bin/image-load" "$WORK_DIR/invalid.tar" \
    > "$WORK_DIR/invalid.stdout" \
    2> "$WORK_DIR/invalid.stderr" ||
    status=$?

test "$status" -eq 125
test ! -s "$WORK_DIR/invalid.stdout"

grep -F 'status 500:' "$WORK_DIR/invalid.stderr"

echo "PASS: Invalid archive rejected"

snapshot_images > "$WORK_DIR/final-images.json"

diff -u \
    "$WORK_DIR/baseline-images.json" \
    "$WORK_DIR/final-images.json"

echo "PASS: Original image inventory restored"
echo "PASS: Native image save/load roundtrip"

COMPLETED=true
