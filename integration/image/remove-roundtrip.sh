#!/usr/bin/env bash
# Native image removal integration test.
# Run against an isolated local Podman service without concurrent mutations.
# Requires a local linux/amd64 busybox:1.37 base image.
# Creates and removes uniquely named image and container fixtures.
# Includes a controlled forced-removal test.
# Uses /tmp for its guarded diagnostic workspace cleanup.
# Set PODKIT_KEEP_EVIDENCE=1 to retain successful run diagnostics.
# Validated against Podman 6.2.1.

set -euo pipefail

export LC_ALL=C

umask 077

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

BASE_IMAGE="docker.io/library/busybox:1.37"
BASE_PLATFORM="linux/amd64"

OWNER_LABEL="io.podkit.integration.remove"
NONCE_LABEL="io.podkit.integration.nonce"
CASE_LABEL="io.podkit.integration.case"

WORK_DIR=""
NONCE=""
PREFIX=""
SOCKET=""
HOST=""
BASE_ID=""

COMPLETED=false

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    exit 1
}

pass() {
    printf 'PASS: %s\n' "$*"
}

local_podman() {
    podman --remote=false "$@"
}

sdk() {
    env \
        -u PODMAN_API_VERSION \
        CONTAINER_HOST="$HOST" \
        "$@"
}

cleanup() {
    local status=$?

    trap - EXIT

    if [[ "$status" -ne 0 ]]; then
        printf '\nRoundtrip failed with status %s\n' \
            "$status" >&2
    fi

    if [[ "$status" -ne 0 || "$COMPLETED" != true ]]; then
        printf 'Diagnostic files: %s\n' "$WORK_DIR" >&2
        printf 'Fixture nonce: %s\n' "$NONCE" >&2
        printf 'Fixture prefix: %s\n' "$PREFIX" >&2
        printf 'Podman host: %s\n' "$HOST" >&2
        printf 'No automatic resource cleanup performed.\n' >&2

        exit "$status"
    fi

    if [[ "${PODKIT_KEEP_EVIDENCE:-0}" == "1" ]]; then
        printf 'Successful run evidence preserved: %s\n' \
            "$WORK_DIR"

        exit 0
    fi

    if [[ ! "$WORK_DIR" =~ ^/tmp/podkit-remove-roundtrip\.[a-zA-Z0-9]{8}$ ]] ||
       [[ ! -d "$WORK_DIR" || -L "$WORK_DIR" || ! -O "$WORK_DIR" ]]
    then
        printf 'Unsafe workspace cleanup refused: %s\n' \
            "$WORK_DIR" >&2

        exit 1
    fi

    if ! rm -r -- "$WORK_DIR"; then
        printf 'Workspace cleanup failed: %s\n' \
            "$WORK_DIR" >&2

        exit 1
    fi

    if [[ -e "$WORK_DIR" || -L "$WORK_DIR" ]]; then
        printf 'Workspace still exists: %s\n' \
            "$WORK_DIR" >&2

        exit 1
    fi

    printf 'PASS: Temporary diagnostic workspace removed\n'

    exit 0
}

# Check the required integration tools.
for executable in \
    go podman curl jq mktemp mkdir rm cat \
    sort comm diff grep env date id dirname sha256sum wc sed
do
    command -v "$executable" >/dev/null 2>&1 ||
        fail "Required command not found: $executable"
done

cd "$ROOT_DIR"

[[ "$(go list -m)" == "github.com/dbuettgen/podkit" ]] ||
    fail "Unexpected Go module"

# Discover the local Podman service.
SOCKET="$(
    local_podman info \
        --format '{{json .Host.RemoteSocket}}' |
        jq -er '
            select(.exists == true) |
            .path |
            select(type == "string" and startswith("/"))
        '
)"

[[ -S "$SOCKET" ]] ||
    fail "Local Podman socket not available: $SOCKET"

HOST="unix://$SOCKET"

PING_RESPONSE="$(
    curl \
        --fail \
        --silent \
        --show-error \
        --max-time 10 \
        --unix-socket "$SOCKET" \
        http://localhost/_ping
)"

[[ "$PING_RESPONSE" == "OK" ]] ||
    fail "Unexpected Podman ping response"

# Require an existing local base image.
local_podman image exists "$BASE_IMAGE" ||
    fail "Required local base image not available: $BASE_IMAGE"

BASE_ID="$(
    local_podman image inspect \
        --format '{{.Id}}' \
        "$BASE_IMAGE"
)"

BASE_ID="${BASE_ID#sha256:}"

[[ "$BASE_ID" =~ ^[0-9a-f]{64}$ ]] ||
    fail "Invalid base image ID"

ACTUAL_PLATFORM="$(
    local_podman image inspect \
        --format '{{.Os}}/{{.Architecture}}' \
        "$BASE_IMAGE"
)"

[[ "$ACTUAL_PLATFORM" == "$BASE_PLATFORM" ]] ||
    fail "Expected base image platform: $BASE_PLATFORM"

# Allocate an isolated integration workspace.
NONCE="$(cat /proc/sys/kernel/random/uuid)"

[[ "$NONCE" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]] ||
    fail "Invalid fixture nonce"

PREFIX="localhost/podkit-sdk-remove-$NONCE"

WORK_DIR="$(
    mktemp -d "/tmp/podkit-remove-roundtrip.XXXXXXXX"
)"

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

mkdir -p \
    "$WORK_DIR/bin" \
    "$WORK_DIR/context" \
    "$WORK_DIR/baseline" \
    "$WORK_DIR/fixtures" \
    "$WORK_DIR/responses" \
    "$WORK_DIR/inventory" \
    "$WORK_DIR/probes"

REMOVE_BIN="$WORK_DIR/bin/image-remove"
EXISTS_BIN="$WORK_DIR/bin/image-exists"
INSPECT_BIN="$WORK_DIR/bin/image-inspect"
CONFLICT_BIN="$WORK_DIR/bin/remove-conflict"

printf 'Podkit Native Image Removal Roundtrip\n'
printf 'Nonce: %s\n' "$NONCE"
printf 'Prefix: %s\n' "$PREFIX"
printf 'Host: %s\n' "$HOST"
printf 'Base image: %s\n' "$BASE_IMAGE"
printf 'Base image ID: %s\n' "$BASE_ID"
printf 'Workspace: %s\n\n' "$WORK_DIR"

pass "Integration environment initialized"

# Compile the SDK examples.
go build -o "$REMOVE_BIN" ./examples/image-remove
go build -o "$EXISTS_BIN" ./examples/image-exists
go build -o "$INSPECT_BIN" ./examples/image-inspect

for executable in "$REMOVE_BIN" "$EXISTS_BIN" "$INSPECT_BIN"; do
    [[ -x "$executable" ]] ||
        fail "SDK executable not available: $executable"
done

pass "SDK examples compiled"

# Verify SDK connectivity against the local service.
sdk "$EXISTS_BIN" "$BASE_IMAGE" \
    > "$WORK_DIR/responses/smoke-exists.stdout" \
    2> "$WORK_DIR/responses/smoke-exists.stderr"

sdk "$INSPECT_BIN" -json "$BASE_IMAGE" \
    > "$WORK_DIR/responses/smoke-inspect.stdout" \
    2> "$WORK_DIR/responses/smoke-inspect.stderr"

jq -e \
    --arg id "$BASE_ID" '
        (.Id | sub("^sha256:"; "")) == $id
    ' "$WORK_DIR/responses/smoke-inspect.stdout" >/dev/null ||
    fail "SDK base image identity mismatch"

pass "SDK connectivity and base image identity"

# Implementation continues with inventory and safety functions.

# Capture resource identities and stable metadata.
capture_inventory() {
    local directory="$1"

    mkdir -p "$directory"

    local_podman images \
        --all --no-trunc --format json \
        > "$directory/images.json"

    local_podman ps \
        --all --no-trunc --format json \
        > "$directory/containers.json"

    local_podman volume ls \
        --format json \
        > "$directory/volumes.json"

    local_podman image inspect "$BASE_IMAGE" \
        > "$directory/base-image.json"

    jq -e '
        type == "array" and
        all(.[];
            (.Id | type == "string") and
            (.Id | test("^(sha256:)?[0-9a-f]{64}$")) and
            has("ParentId")
        )
    ' "$directory/images.json" >/dev/null ||
        fail "Invalid image inventory"

    jq -e '
        type == "array" and
        all(.[];
            (.Id | type == "string") and
            (.Id | test("^[0-9a-f]{64}$"))
        )
    ' "$directory/containers.json" >/dev/null ||
        fail "Invalid container inventory"

    jq -e '
        type == "array" and
        all(.[];
            (.Name | type == "string" and length > 0)
        )
    ' "$directory/volumes.json" >/dev/null ||
        fail "Invalid volume inventory"

    jq -e --arg id "$BASE_ID" '
        type == "array" and
        length == 1 and
        (.[0].Id | sub("^sha256:"; "")) == $id
    ' "$directory/base-image.json" >/dev/null ||
        fail "Original base image identity changed"

    jq -r '.[].Id | sub("^sha256:"; "")' \
        "$directory/images.json" |
        sort -u > "$directory/image-ids.txt"

    jq -r '.[].Id' \
        "$directory/containers.json" |
        sort -u > "$directory/container-ids.txt"

    jq -eS 'sort_by(.Id, .Repository, .Tag)' \
        "$directory/images.json" \
        > "$directory/images-normalized.json"

    jq -eS '
        map(del(.Status, .CreatedAt)) |
        sort_by(.Id)
    ' "$directory/containers.json" \
        > "$directory/containers-normalized.json"

    jq -eS 'sort_by(.Name)' \
        "$directory/volumes.json" \
        > "$directory/volumes-normalized.json"

    jq -eS . \
        "$directory/base-image.json" \
        > "$directory/base-normalized.json"

    # Preserve the actual state of every existing container.
    mkdir -p "$directory/container-states"

    local container_id

    while IFS= read -r container_id; do
        [[ "$container_id" =~ ^[0-9a-f]{64}$ ]] ||
            fail "Invalid container identity"

        local_podman container inspect "$container_id" \
            > "$directory/container-states/$container_id.json"

        jq -eS --arg id "$container_id" '
            select(
                type == "array" and
                length == 1 and
                .[0].Id == $id
            ) |
            .[0] |
            {Id, Name, Image, ImageName, State}
        ' "$directory/container-states/$container_id.json" \
            > "$directory/container-states/$container_id.normalized"
    done < "$directory/container-ids.txt"
}

# Compare complete resource inventories.
assert_inventory_unchanged() {
    local before="$1"
    local after="$2"
    local filename

    for filename in \
        image-ids.txt \
        container-ids.txt \
        images-normalized.json \
        containers-normalized.json \
        volumes-normalized.json \
        base-normalized.json
    do
        diff -u "$before/$filename" "$after/$filename" ||
            fail "Inventory changed: $filename"
    done

    local container_id

    while IFS= read -r container_id; do
        diff -u \
            "$before/container-states/$container_id.normalized" \
            "$after/container-states/$container_id.normalized" ||
            fail "Container state changed: $container_id"
    done < "$before/container-ids.txt"
}

# Verify restoration of the original resource inventory.
assert_baseline_restored() {
    local directory="$1"

    capture_inventory "$directory"

    assert_inventory_unchanged \
        "$WORK_DIR/baseline" \
        "$directory"

    pass "Original resource inventory restored"
}

# Verify exact image additions and removals.
assert_image_delta() {
    local before="$1"
    local after="$2"
    local expected_added="$3"
    local expected_removed="$4"

    comm -13 \
        "$before/image-ids.txt" \
        "$after/image-ids.txt" \
        > "$after/added-image-ids.txt"

    comm -23 \
        "$before/image-ids.txt" \
        "$after/image-ids.txt" \
        > "$after/removed-image-ids.txt"

    local actual_added
    local actual_removed

    actual_added="$(cat "$after/added-image-ids.txt")"
    actual_removed="$(cat "$after/removed-image-ids.txt")"

    [[ "$actual_added" == "$expected_added" ]] ||
        fail "Unexpected image additions: $actual_added"

    [[ "$actual_removed" == "$expected_removed" ]] ||
        fail "Unexpected image removals: $actual_removed"
}

# Require absence through both the local CLI and SDK.
assert_image_absent() {
    local reference="$1"
    local status=0

    local_podman image exists "$reference" ||
        status=$?

    [[ "$status" -eq 1 ]] ||
        fail "Expected CLI image absence: $reference (status $status)"

    status=0

    sdk "$EXISTS_BIN" "$reference" ||
        status=$?

    [[ "$status" -eq 1 ]] ||
        fail "Expected SDK image absence: $reference (status $status)"
}

# Require existence through both interfaces.
assert_image_present() {
    local reference="$1"

    local_podman image exists "$reference" ||
        fail "Expected CLI image existence: $reference"

    sdk "$EXISTS_BIN" "$reference" ||
        fail "Expected SDK image existence: $reference"
}

# Reject images with direct child images.
assert_no_children() {
    local image_id="$1"
    local inventory_file="$2"

    [[ "$image_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Invalid image identity"

    jq -e --arg id "$image_id" '
        type == "array" and
        all(.[];
            has("ParentId") and
            (
                (.ParentId // "") |
                sub("^sha256:"; "")
            ) != $id
        )
    ' "$inventory_file" >/dev/null ||
        fail "Image has children or invalid parent metadata: $image_id"
}

# Reject images with dependent containers.
assert_no_dependents() {
    local image_id="$1"
    local evidence_file="$2"

    [[ "$image_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Invalid image identity"

    local_podman ps \
        --all \
        --no-trunc \
        --filter "ancestor=$image_id" \
        --format json \
        > "$evidence_file"

    jq -e '
        type == "array" and length == 0
    ' "$evidence_file" >/dev/null ||
        fail "Image has dependent containers: $image_id"
}

# Capture the original resource inventory before creating fixtures.
capture_inventory "$WORK_DIR/baseline"

printf '\nOriginal resource inventory:\n'

printf 'Images: %s\n' \
    "$(wc -l < "$WORK_DIR/baseline/image-ids.txt")"

printf 'Containers: %s\n' \
    "$(wc -l < "$WORK_DIR/baseline/container-ids.txt")"

printf 'Volumes: %s\n' \
    "$(jq length "$WORK_DIR/baseline/volumes.json")"

pass "Dynamic resource baseline captured"

# Verify the read-only inventory and existence checks.
assert_baseline_restored "$WORK_DIR/inventory/preflight"

assert_image_delta \
    "$WORK_DIR/baseline" \
    "$WORK_DIR/inventory/preflight" \
    "" \
    ""

assert_image_present "$BASE_IMAGE"
assert_image_present "$BASE_ID"

assert_image_absent "$PREFIX:missing"

pass "Inventory and safety preflight"

# Prepare a minimal, locally built image fixture.
prepare_build_context() {
    cat > "$WORK_DIR/context/Containerfile" <<'CONTAINERFILE'
FROM docker.io/library/busybox:1.37

ARG TEST_NONCE
ARG TEST_CASE

LABEL io.podkit.integration.remove="true"
LABEL io.podkit.integration.nonce="${TEST_NONCE}"
LABEL io.podkit.integration.case="${TEST_CASE}"

COPY payload.txt /payload.txt

CMD ["cat", "/payload.txt"]
CONTAINERFILE

    printf 'Podkit native image removal SDK integration\n' \
        > "$WORK_DIR/context/payload.txt"

    (
        cd "$WORK_DIR/context"

        sha256sum Containerfile payload.txt \
            > SHA256SUMS
    )

    pass "Fixture build context prepared"
}

# Verify fixture ownership, identity, tags, and parent boundary.
assert_fixture_identity() {
    local case_name="$1"
    local image_id="$2"
    local evidence_dir="$3"

    shift 3

    [[ "$case_name" =~ ^[a-z][a-z0-9-]*$ ]] ||
        fail "Invalid fixture case: $case_name"

    [[ "$image_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Invalid fixture image ID"

    [[ "$#" -gt 0 ]] ||
        fail "Expected fixture tags are missing"

    local status=0

    grep -Fxq "$image_id" \
        "$WORK_DIR/baseline/image-ids.txt" ||
        status=$?

    [[ "$status" -eq 1 ]] ||
        fail "Fixture identity overlaps the original baseline"

    mkdir -p "$evidence_dir"

    local expected_tags

    expected_tags="$(
        printf '%s\n' "$@" |
            jq -R . |
            jq -s 'sort'
    )"

    local_podman image inspect "$image_id" \
        > "$evidence_dir/inspect.json"

    jq -e \
        --arg id "$image_id" \
        --arg nonce "$NONCE" \
        --arg case_name "$case_name" \
        --arg owner_label "$OWNER_LABEL" \
        --arg nonce_label "$NONCE_LABEL" \
        --arg case_label "$CASE_LABEL" \
        --argjson tags "$expected_tags" '
        type == "array" and
        length == 1 and
        (.[0] |
            (.Id | sub("^sha256:"; "")) == $id and
            .Labels[$owner_label] == "true" and
            .Labels[$nonce_label] == $nonce and
            .Labels[$case_label] == $case_name and
            ((.RepoTags // []) | sort) == $tags and
            has("Parent") and
            .Parent == "" and
            .Os == "linux" and
            .Architecture == "amd64"
        )
    ' "$evidence_dir/inspect.json" >/dev/null ||
        fail "Fixture ownership or metadata mismatch: $case_name"

    local reference
    local resolved_id

    for reference in "$@"; do
        [[ "$reference" == "$PREFIX:"* ]] ||
            fail "Reference outside fixture namespace: $reference"

        resolved_id="$(
            local_podman image inspect \
                --format '{{.Id}}' \
                "$reference"
        )"

        resolved_id="${resolved_id#sha256:}"

        [[ "$resolved_id" == "$image_id" ]] ||
            fail "Fixture reference identity mismatch: $reference"
    done

    pass "Fixture identity verified: $case_name"
}

# Compare protected resources while a fixture exists.
assert_protected_inventory() {
    local directory="$1"
    local image_id="$2"
    local container_id="${3:-}"

    [[ "$image_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Invalid fixture image identity"

    if [[ -n "$container_id" ]]; then
        [[ "$container_id" =~ ^[0-9a-f]{64}$ ]] ||
            fail "Invalid fixture container identity"
    fi

    jq -eS --arg id "$image_id" '
        map(
            select(
                (.Id | sub("^sha256:"; "")) != $id
            )
        ) |
        sort_by(.Id, .Repository, .Tag)
    ' "$directory/images.json" \
        > "$directory/protected-images.json"

    diff -u \
        "$WORK_DIR/baseline/images-normalized.json" \
        "$directory/protected-images.json" ||
        fail "Protected image metadata changed"

    jq -eS --arg id "$container_id" '
        map(select(.Id != $id)) |
        map(del(.Status, .CreatedAt)) |
        sort_by(.Id)
    ' "$directory/containers.json" \
        > "$directory/protected-containers.json"

    diff -u \
        "$WORK_DIR/baseline/containers-normalized.json" \
        "$directory/protected-containers.json" ||
        fail "Protected container inventory changed"

    local protected_id

    while IFS= read -r protected_id; do
        diff -u \
            "$WORK_DIR/baseline/container-states/$protected_id.normalized" \
            "$directory/container-states/$protected_id.normalized" ||
            fail "Protected container state changed: $protected_id"
    done < "$WORK_DIR/baseline/container-ids.txt"

    diff -u \
        "$WORK_DIR/baseline/base-normalized.json" \
        "$directory/base-normalized.json" ||
        fail "Protected base image changed"

    diff -u \
        "$WORK_DIR/baseline/volumes-normalized.json" \
        "$directory/volumes-normalized.json" ||
        fail "Protected volume inventory changed"

    pass "Protected resource inventory unchanged"
}

# Build an isolated image without pulling external images.
create_fixture() {
    local case_name="$1"

    [[ "$case_name" =~ ^[a-z][a-z0-9-]*$ ]] ||
        fail "Invalid fixture case: $case_name"

    local reference="$PREFIX:$case_name"
    local directory="$WORK_DIR/fixtures/$case_name"

    [[ ! -e "$directory" ]] ||
        fail "Fixture directory already exists: $case_name"

    mkdir "$directory"

    assert_baseline_restored "$directory/before-create"

    assert_image_absent "$reference"

    (
        cd "$WORK_DIR/context"
        sha256sum -c SHA256SUMS
    )

    printf '%s\n' "$reference" \
        > "$directory/reference.txt"

    local status=0

    local_podman build \
        --pull=never \
        --platform "$BASE_PLATFORM" \
        --format oci \
        --layers=false \
        --no-cache \
        --rm=true \
        --force-rm=true \
        --build-arg "TEST_NONCE=$NONCE" \
        --build-arg "TEST_CASE=$case_name" \
        --tag "$reference" \
        --file "$WORK_DIR/context/Containerfile" \
        "$WORK_DIR/context" \
        > "$directory/build.stdout" \
        2> "$directory/build.stderr" ||
        status=$?

    printf '%s\n' "$status" \
        > "$directory/build.exit-code"

    [[ "$status" -eq 0 ]] ||
        fail "Fixture build failed: $case_name"

    local image_id

    image_id="$(
        local_podman image inspect \
            --format '{{.Id}}' \
            "$reference"
    )"

    image_id="${image_id#sha256:}"

    [[ "$image_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Invalid built image identity"

    printf '%s\n' "$image_id" \
        > "$directory/image-id.txt"

    assert_fixture_identity \
        "$case_name" \
        "$image_id" \
        "$directory/identity" \
        "$reference"

    capture_inventory "$directory/after-create"

    assert_image_delta \
        "$WORK_DIR/baseline" \
        "$directory/after-create" \
        "$image_id" \
        ""

    assert_protected_inventory \
        "$directory/after-create" \
        "$image_id"

    assert_no_children \
        "$image_id" \
        "$directory/after-create/images.json"

    assert_no_dependents \
        "$image_id" \
        "$directory/after-create/dependent-containers.json"

    assert_image_present "$reference"
    assert_image_present "$image_id"

    sdk "$INSPECT_BIN" -json "$reference" \
        > "$directory/sdk-inspect.json" \
        2> "$directory/sdk-inspect.stderr"

    jq -e --arg id "$image_id" '
        (.Id | sub("^sha256:"; "")) == $id
    ' "$directory/sdk-inspect.json" >/dev/null ||
        fail "SDK fixture identity mismatch"

    jq -n \
        --arg case_name "$case_name" \
        --arg nonce "$NONCE" \
        --arg reference "$reference" \
        --arg id "$image_id" '
        {
            case: $case_name,
            nonce: $nonce,
            reference: $reference,
            image_id: $id,
            ownership_verified: true,
            exact_inventory_delta: true,
            protected_inventory_unchanged: true,
            no_dependent_containers: true,
            no_child_images: true
        }
    ' > "$directory/result.json"

    pass "Fixture created and verified: $case_name"
}

# Revalidate an ordinary fixture immediately before removal.
verify_removal_fixture() {
    local case_name="$1"
    local target="$2"
    local stage="$3"

    shift 3

    [[ "$case_name" =~ ^[a-z][a-z0-9-]*$ ]] ||
        fail "Invalid fixture case"

    [[ "$stage" =~ ^[a-z][a-z0-9-]*$ ]] ||
        fail "Invalid verification stage"

    local directory="$WORK_DIR/fixtures/$case_name"
    local evidence_dir="$directory/safety-$stage"

    [[ -f "$directory/image-id.txt" ]] ||
        fail "Fixture identity file missing"

    [[ ! -e "$evidence_dir" ]] ||
        fail "Safety evidence directory already exists"

    local image_id

    image_id="$(cat "$directory/image-id.txt")"

    jq -e \
        --arg id "$image_id" \
        --arg nonce "$NONCE" \
        --arg case_name "$case_name" \
        --arg reference "$PREFIX:$case_name" '
        .image_id == $id and
        .nonce == $nonce and
        .case == $case_name and
        .reference == $reference and
        .ownership_verified == true and
        .exact_inventory_delta == true and
        .protected_inventory_unchanged == true and
        .no_dependent_containers == true and
        .no_child_images == true
    ' "$directory/result.json" >/dev/null ||
        fail "Invalid persisted fixture identity"

    mkdir "$evidence_dir"

    local target_verified=false
    local reference

    if [[ "$target" == "$image_id" ]]; then
        target_verified=true
    fi

    for reference in "$@"; do
        if [[ "$target" == "$reference" ]]; then
            target_verified=true
        fi
    done

    [[ "$target_verified" == true ]] ||
        fail "Removal target outside verified fixture identity"

    assert_fixture_identity \
        "$case_name" \
        "$image_id" \
        "$evidence_dir/identity" \
        "$@"

    capture_inventory "$evidence_dir"

    assert_image_delta \
        "$WORK_DIR/baseline" \
        "$evidence_dir" \
        "$image_id" \
        ""

    assert_protected_inventory \
        "$evidence_dir" \
        "$image_id"

    assert_no_children \
        "$image_id" \
        "$evidence_dir/images.json"

    assert_no_dependents \
        "$image_id" \
        "$evidence_dir/dependent-containers.json"

    assert_image_present "$target"

    printf '%s\n' "$target" \
        > "$evidence_dir/removal-target.txt"

    pass "Pre-removal safety gate: $case_name ($stage)"
}

# Initialize the shared fixture build context.
prepare_build_context

pass "Fixture creation and ownership functions initialized"

# Execute exactly one native SDK removal request.
execute_removal() {
    local request_name="$1"
    local target="$2"

    shift 2

    [[ "$request_name" =~ ^[a-z][a-z0-9-]*$ ]] ||
        fail "Invalid removal request name"

    [[ "$target" == "$PREFIX:"* ||
       "$target" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Invalid removal target"

    local directory="$WORK_DIR/responses/$request_name"

    [[ ! -e "$directory" ]] ||
        fail "Removal request already recorded: $request_name"

    mkdir "$directory"

    printf '%s\n' "$target" \
        > "$directory/target.txt"

    printf '%s\n' "$@" \
        > "$directory/options.txt"

    local status=0

    sdk "$REMOVE_BIN" "$@" "$target" \
        > "$directory/remove.stdout" \
        2> "$directory/remove.stderr" ||
        status=$?

    printf '%s\n' "$status" \
        > "$directory/remove.exit-code"

    printf '\nRemoval request: %s\n' "$request_name"
    printf 'Target: %s\n' "$target"
    printf 'Exit code: %s\n' "$status"

    cat "$directory/remove.stdout"
    cat "$directory/remove.stderr"

    # Capture the actual resource state even after a failed request.
    capture_inventory "$directory/after-remove"
}

# Validate a successful native removal report.
assert_removal_report() {
    local request_name="$1"
    local expected_deleted="$2"
    local expected_untagged="$3"

    local directory="$WORK_DIR/responses/$request_name"

    [[ "$(cat "$directory/remove.exit-code")" == "0" ]] ||
        fail "Removal request failed: $request_name"

    jq -e \
        --argjson deleted "$expected_deleted" \
        --argjson untagged "$expected_untagged" '
        type == "object" and
        has("Deleted") and
        has("Untagged") and
        has("ExitCode") and
        has("Errors") and
        .ExitCode == 0 and
        (.Errors // []) == [] and
        ((.Deleted // []) | sort) == ($deleted | sort) and
        ((.Untagged // []) | sort) == ($untagged | sort)
    ' "$directory/remove.stdout" >/dev/null ||
        fail "Unexpected removal report: $request_name"

    pass "Removal report verified: $request_name"
}

# Validate an expected API error reported by the SDK example.
assert_removal_error() {
    local request_name="$1"
    local expected_status="$2"

    local directory="$WORK_DIR/responses/$request_name"

    [[ "$(cat "$directory/remove.exit-code")" == "125" ]] ||
        fail "Unexpected removal error exit code: $request_name"

    [[ ! -s "$directory/remove.stdout" ]] ||
        fail "Unexpected report on API error: $request_name"

    grep -Eq \
        "DELETE /v[^/]+/libpod/images/.*: status ${expected_status}:" \
        "$directory/remove.stderr" ||
        fail "Expected HTTP status $expected_status: $request_name"

    pass "Expected HTTP $expected_status verified: $request_name"
}

# Verify complete removal by image reference or full image ID.
test_single_image_removal() {
    local case_name="$1"

    case "$case_name" in
        by-name|by-id)
            ;;
        *)
            fail "Unsupported single-image removal case"
            ;;
    esac

    printf '\n=== Single Image Removal: %s ===\n' "$case_name"

    create_fixture "$case_name"

    local directory="$WORK_DIR/fixtures/$case_name"
    local reference="$PREFIX:$case_name"
    local image_id
    local target

    image_id="$(cat "$directory/image-id.txt")"

    local -a options=()

    case "$case_name" in
        by-name)
            target="$reference"
            ;;
        by-id)
            target="$image_id"

            options=(
                -force=false
                -ignore=false
                -lookup-manifest=false
            )
            ;;
    esac

    verify_removal_fixture \
        "$case_name" \
        "$target" \
        "before-remove" \
        "$reference"

    [[ "$(cat "$directory/safety-before-remove/removal-target.txt")" == "$target" ]] ||
        fail "Verified removal target mismatch"

    execute_removal \
        "$case_name" \
        "$target" \
        "${options[@]}"

    local response_dir="$WORK_DIR/responses/$case_name"
    local expected_deleted
    local expected_untagged

    expected_deleted="$(
        jq -cn --arg id "$image_id" '[$id]'
    )"

    expected_untagged="$(
        jq -cn --arg reference "$reference" '[$reference]'
    )"

    assert_removal_report \
        "$case_name" \
        "$expected_deleted" \
        "$expected_untagged"

    assert_image_delta \
        "$directory/safety-before-remove" \
        "$response_dir/after-remove" \
        "" \
        "$image_id"

    assert_inventory_unchanged \
        "$WORK_DIR/baseline" \
        "$response_dir/after-remove"

    assert_image_absent "$reference"
    assert_image_absent "$image_id"

    assert_image_present "$BASE_IMAGE"
    assert_image_present "$BASE_ID"

    pass "Original resource inventory restored"

    pass "Single image removal: $case_name"
}

# Verify missing-image behavior with omitted and explicit options.
test_missing_image() {
    local reference="$PREFIX:missing"
    local request_name

    printf '\n=== Missing Image Removal ===\n'

    for request_name in \
        missing-default \
        missing-ignore-false \
        missing-ignore-true
    do
        local -a options=()

        case "$request_name" in
            missing-default)
                ;;
            missing-ignore-false)
                options=(-ignore=false)
                ;;
            missing-ignore-true)
                options=(-ignore=true)
                ;;
        esac

        assert_baseline_restored \
            "$WORK_DIR/inventory/$request_name-before"

        assert_image_absent "$reference"

        execute_removal \
            "$request_name" \
            "$reference" \
            "${options[@]}"

        local response_dir="$WORK_DIR/responses/$request_name"

        case "$request_name" in
            missing-default|missing-ignore-false)
                assert_removal_error \
                    "$request_name" \
                    404
                ;;
            missing-ignore-true)
                assert_removal_report \
                    "$request_name" \
                    '[]' \
                    '[]'
                ;;
        esac

        assert_image_delta \
            "$WORK_DIR/inventory/$request_name-before" \
            "$response_dir/after-remove" \
            "" \
            ""

        assert_inventory_unchanged \
            "$WORK_DIR/baseline" \
            "$response_dir/after-remove"

        assert_image_absent "$reference"

        assert_image_present "$BASE_IMAGE"
        assert_image_present "$BASE_ID"

        pass "Missing image behavior: $request_name"
    done

    pass "All missing image removal cases"
}

# Run the basic native image removal cases.
test_single_image_removal "by-name"
test_single_image_removal "by-id"
test_missing_image

assert_baseline_restored "$WORK_DIR/inventory/after-basic-removal"

pass "Basic native image removal tests (5/5)"

# Add a second reference to an isolated image fixture.
prepare_multi_tag_fixture() {
    local case_name="multi-tag"
    local reference="$PREFIX:$case_name"
    local alias_reference="$PREFIX:multi-tag-alias"
    local directory="$WORK_DIR/fixtures/$case_name"

    create_fixture "$case_name"

    local image_id

    image_id="$(cat "$directory/image-id.txt")"

    assert_image_absent "$alias_reference"

    verify_removal_fixture \
        "$case_name" \
        "$image_id" \
        "before-tag" \
        "$reference"

    local status=0

    local_podman tag "$image_id" "$alias_reference" \
        > "$directory/tag.stdout" \
        2> "$directory/tag.stderr" ||
        status=$?

    printf '%s\n' "$status" \
        > "$directory/tag.exit-code"

    [[ "$status" -eq 0 ]] ||
        fail "Multi-tag fixture tagging failed"

    printf '%s\n' "$alias_reference" \
        > "$directory/alias-reference.txt"

    assert_fixture_identity \
        "$case_name" \
        "$image_id" \
        "$directory/multi-tag-identity" \
        "$reference" \
        "$alias_reference"

    capture_inventory "$directory/after-tag"

    assert_image_delta \
        "$directory/after-create" \
        "$directory/after-tag" \
        "" \
        ""

    assert_image_delta \
        "$WORK_DIR/baseline" \
        "$directory/after-tag" \
        "$image_id" \
        ""

    assert_protected_inventory \
        "$directory/after-tag" \
        "$image_id"

    assert_no_children \
        "$image_id" \
        "$directory/after-tag/images.json"

    assert_no_dependents \
        "$image_id" \
        "$directory/after-tag/dependent-containers.json"

    assert_image_present "$reference"
    assert_image_present "$alias_reference"
    assert_image_present "$image_id"

    printf 'Image inventory entries: '
    jq length "$directory/after-tag/images.json"

    printf 'Unique image identities: '
    wc -l < "$directory/after-tag/image-ids.txt"

    pass "Multi-tag fixture created and verified"
}

# Verify untagging followed by complete image removal.
test_multi_tag_removal() {
    local case_name="multi-tag"
    local reference="$PREFIX:$case_name"
    local alias_reference="$PREFIX:multi-tag-alias"
    local directory="$WORK_DIR/fixtures/$case_name"

    printf '\n=== Multi-Tag Image Removal ===\n'

    prepare_multi_tag_fixture

    local image_id
    local expected_deleted
    local expected_primary
    local expected_alias

    image_id="$(cat "$directory/image-id.txt")"

    expected_deleted="$(
        jq -cn --arg id "$image_id" '[$id]'
    )"

    expected_primary="$(
        jq -cn --arg reference "$reference" '[$reference]'
    )"

    expected_alias="$(
        jq -cn --arg reference "$alias_reference" '[$reference]'
    )"

    # Remove the primary tag while preserving the image.
    verify_removal_fixture \
        "$case_name" \
        "$reference" \
        "first" \
        "$reference" \
        "$alias_reference"

    [[ "$(cat "$directory/safety-first/removal-target.txt")" == "$reference" ]] ||
        fail "Multi-tag primary target mismatch"

    execute_removal \
        "multi-tag-first" \
        "$reference"

    local first_dir="$WORK_DIR/responses/multi-tag-first/after-remove"

    assert_removal_report \
        "multi-tag-first" \
        '[]' \
        "$expected_primary"

    assert_image_delta \
        "$directory/safety-first" \
        "$first_dir" \
        "" \
        ""

    assert_image_delta \
        "$WORK_DIR/baseline" \
        "$first_dir" \
        "$image_id" \
        ""

    assert_protected_inventory \
        "$first_dir" \
        "$image_id"

    assert_fixture_identity \
        "$case_name" \
        "$image_id" \
        "$directory/after-first-identity" \
        "$alias_reference"

    assert_no_children \
        "$image_id" \
        "$first_dir/images.json"

    assert_no_dependents \
        "$image_id" \
        "$first_dir/dependent-containers.json"

    assert_image_absent "$reference"
    assert_image_present "$alias_reference"
    assert_image_present "$image_id"

    sdk "$INSPECT_BIN" -json "$alias_reference" \
        > "$directory/after-first-sdk-inspect.json" \
        2> "$directory/after-first-sdk-inspect.stderr"

    jq -e --arg id "$image_id" '
        (.Id | sub("^sha256:"; "")) == $id
    ' "$directory/after-first-sdk-inspect.json" >/dev/null ||
        fail "Remaining SDK image identity mismatch"

    pass "Multi-tag primary reference removed"
    pass "Multi-tag image identity preserved"

    # Remove the final reference and its isolated image.
    assert_image_absent "$reference"

    verify_removal_fixture \
        "$case_name" \
        "$alias_reference" \
        "final" \
        "$alias_reference"

    [[ "$(cat "$directory/safety-final/removal-target.txt")" == "$alias_reference" ]] ||
        fail "Multi-tag final target mismatch"

    execute_removal \
        "multi-tag-final" \
        "$alias_reference"

    local final_dir="$WORK_DIR/responses/multi-tag-final/after-remove"

    assert_removal_report \
        "multi-tag-final" \
        "$expected_deleted" \
        "$expected_alias"

    assert_image_delta \
        "$directory/safety-final" \
        "$final_dir" \
        "" \
        "$image_id"

    assert_inventory_unchanged \
        "$WORK_DIR/baseline" \
        "$final_dir"

    assert_image_absent "$reference"
    assert_image_absent "$alias_reference"
    assert_image_absent "$image_id"

    assert_image_present "$BASE_IMAGE"
    assert_image_present "$BASE_ID"

    pass "Multi-tag final reference removed"
    pass "Multi-tag image completely removed"
    pass "Original resource inventory restored"
    pass "Multi-tag image removal tests (2/2)"
}

# Run the multi-tag native image removal cases.
test_multi_tag_removal

assert_baseline_restored "$WORK_DIR/inventory/after-multi-tag"

pass "Native image removal tests completed (7/7)"

# Verify exact container identity changes between inventories.
assert_container_delta() {
    local before="$1"
    local after="$2"
    local expected_added="$3"
    local expected_removed="$4"

    comm -13 \
        "$before/container-ids.txt" \
        "$after/container-ids.txt" \
        > "$after/added-container-ids.txt"

    comm -23 \
        "$before/container-ids.txt" \
        "$after/container-ids.txt" \
        > "$after/removed-container-ids.txt"

    [[ "$(cat "$after/added-container-ids.txt")" == "$expected_added" ]] ||
        fail "Unexpected container additions"

    [[ "$(cat "$after/removed-container-ids.txt")" == "$expected_removed" ]] ||
        fail "Unexpected container removals"
}

# Verify that a container does not exist in local storage.
assert_container_absent() {
    local reference="$1"
    local rc=0

    local_podman container exists "$reference" || rc=$?

    [[ "$rc" -eq 1 ]] ||
        fail "Container absence not confirmed: $reference"
}

# Verify ownership and state of the dependency container.
assert_dependency_container_identity() {
    local container_id="$1"
    local container_name="$2"
    local image_id="$3"
    local directory="$4"

    [[ "$container_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Invalid dependency container ID"

    if grep -Fxq "$container_id" \
        "$WORK_DIR/baseline/container-ids.txt"
    then
        fail "Dependency container belongs to protected inventory"
    fi

    local_podman container inspect "$container_id" \
        > "$directory/container-inspect.json"

    jq -e \
        --arg id "$container_id" \
        --arg name "$container_name" \
        --arg image "$image_id" \
        --arg nonce "$NONCE" \
        --arg owner_label "$OWNER_LABEL" \
        --arg nonce_label "$NONCE_LABEL" \
        --arg case_label "$CASE_LABEL" '
        type == "array" and
        length == 1 and
        (
            .[0] |
            .Id == $id and
            .Name == $name and
            (.Image | sub("^sha256:"; "")) == $image and
            .Config.Labels[$owner_label] == "true" and
            .Config.Labels[$nonce_label] == $nonce and
            .Config.Labels[$case_label] == "dependency" and
            .State.Status == "created" and
            .State.Running == false and
            .State.Pid == 0 and
            (.Mounts // []) == [] and
            (.Pod // "") == "" and
            .IsInfra == false
        )
    ' "$directory/container-inspect.json" >/dev/null ||
        fail "Dependency container identity or state mismatch"

    pass "Dependency container ownership and state verified"
}

verify_dependency_fixture() {
    local stage="$1"

    local fixture_dir="$WORK_DIR/fixtures/dependency"
    local directory="$fixture_dir/safety-$stage"

    mkdir -p "$directory"

    local image_id
    local container_id
    local reference
    local container_name

    image_id="$(cat "$fixture_dir/image-id.txt")"
    container_id="$(cat "$fixture_dir/container-id.txt")"
    reference="$(cat "$fixture_dir/reference.txt")"
    container_name="$(cat "$fixture_dir/container-name.txt")"

    [[ "$reference" == "${PREFIX}:dependency" ]] ||
        fail "Unexpected dependency image reference"

    [[ "$container_name" == "podkit-sdk-remove-${NONCE}-dependency" ]] ||
        fail "Unexpected dependency container name"

    assert_fixture_identity \
        dependency \
        "$image_id" \
        "$directory" \
        "$reference"

    capture_inventory "$directory"

    assert_image_delta \
        "$WORK_DIR/baseline" \
        "$directory" \
        "$image_id" \
        ""

    assert_container_delta \
        "$WORK_DIR/baseline" \
        "$directory" \
        "$container_id" \
        ""

    assert_protected_inventory \
        "$directory" \
        "$image_id" \
        "$container_id"

    assert_no_children \
        "$image_id" \
        "$directory/images.json"

    assert_dependency_container_identity \
        "$container_id" \
        "$container_name" \
        "$image_id" \
        "$directory"

    # Include external storage containers in the dependency check.
    local_podman ps \
        --all \
        --external \
        --no-trunc \
        --filter "ancestor=$image_id" \
        --format json \
        > "$directory/dependent-containers.json"

    jq -e \
        --arg container "$container_id" \
        --arg image "$image_id" '
        type == "array" and
        length == 1 and
        .[0].Id == $container and
        (.[0].ImageID | sub("^sha256:"; "")) == $image
    ' "$directory/dependent-containers.json" >/dev/null ||
        fail "Unexpected image dependencies"

    # Confirm that the SDK resolves the same owned image.
    sdk "$INSPECT_BIN" \
        -json \
        "$reference" \
        > "$directory/sdk-inspect.json"

    jq -e \
        --arg id "$image_id" \
        --arg reference "$reference" \
        --arg nonce "$NONCE" \
        --arg nonce_label "$NONCE_LABEL" '
        .Id == $id and
        .Parent == "" and
        .RepoTags == [$reference] and
        .Labels[$nonce_label] == $nonce
    ' "$directory/sdk-inspect.json" >/dev/null ||
        fail "SDK dependency image identity mismatch"

    printf '%s\n' "$reference" \
        > "$directory/removal-target.txt"

    pass "Exactly one owned dependent container verified"
    pass "Dependency safety gate: $stage"
}

create_dependency_container() {
    local directory="$WORK_DIR/fixtures/dependency"

    local image_id
    local reference
    local container_name

    image_id="$(cat "$directory/image-id.txt")"
    reference="$(cat "$directory/reference.txt")"
    container_name="podkit-sdk-remove-${NONCE}-dependency"

    verify_removal_fixture \
        dependency \
        "$reference" \
        before-container \
        "$reference"

    assert_container_absent "$container_name"

    printf '%s\n' "$container_name" \
        > "$directory/container-name.txt"

    local_podman create \
        --pull=never \
        --network=none \
        --name "$container_name" \
        --label "$OWNER_LABEL=true" \
        --label "$NONCE_LABEL=$NONCE" \
        --label "$CASE_LABEL=dependency" \
        "$image_id" \
        > "$directory/container-create.stdout" \
        2> "$directory/container-create.stderr"

    local container_id

    container_id="$(cat "$directory/container-create.stdout")"

    [[ "$container_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Container creation did not return a full ID"

    printf '%s\n' "$container_id" \
        > "$directory/container-id.txt"

    verify_dependency_fixture after-container

    pass "Dependency container created and verified"
}

build_conflict_probe() {
    mkdir -p "$WORK_DIR/probes"

    cat > "$WORK_DIR/probes/remove-conflict.go" <<'GOEOF'
package main

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "os"
    "reflect"
    "time"

    "github.com/dbuettgen/podkit/api/types/image"
    "github.com/dbuettgen/podkit/client"
    "github.com/dbuettgen/podkit/errdefs"
)

func run() error {
    if len(os.Args) != 2 {
        return errors.New("expected exactly one fixture reference")
    }

    nonce := os.Getenv("SDK_REMOVE_NONCE")
    reference := os.Args[1]

    if nonce == "" ||
        reference != "localhost/podkit-sdk-remove-"+nonce+":dependency" {
        return errors.New("unexpected fixture reference")
    }

    host := os.Getenv("CONTAINER_HOST")
    if host == "" {
        return errors.New("missing Podman host")
    }

    cli, err := client.New(client.WithHost(host))
    if err != nil {
        return err
    }
    defer cli.Close()

    ctx, cancel := context.WithTimeout(
        context.Background(),
        30*time.Second,
    )
    defer cancel()

    force := false

    report, removeErr := cli.RemoveImage(
        ctx,
        reference,
        image.RemoveOptions{
            Force: &force,
        },
    )

    var apiErr *client.APIError

    isAPIError := errors.As(removeErr, &apiErr)
    isConflict := errdefs.IsConflict(removeErr)
    isNotFound := errdefs.IsNotFound(removeErr)

    zeroReport := reflect.DeepEqual(
        report,
        image.RemoveReport{},
    )

    status := 0

    if isAPIError {
        status = apiErr.StatusCode
    }

    passed := removeErr != nil &&
        isAPIError &&
        status == http.StatusConflict &&
        isConflict &&
        !isNotFound &&
        zeroReport

    result := map[string]any{
        "reference": reference,
        "force": force,
        "status_code": status,
        "error_type": fmt.Sprintf("%T", removeErr),
        "error_message": fmt.Sprint(removeErr),
        "is_api_error": isAPIError,
        "is_conflict": isConflict,
        "is_not_found": isNotFound,
        "zero_report": zeroReport,
        "report": report,
        "passed": passed,
    }

    encoder := json.NewEncoder(os.Stdout)
    encoder.SetIndent("", "  ")

    if err := encoder.Encode(result); err != nil {
        return err
    }

    if !passed {
        return errors.New("SDK conflict contract mismatch")
    }

    return nil
}

func main() {
    if err := run(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}
GOEOF

    go build \
        -o "$WORK_DIR/bin/remove-conflict" \
        "$WORK_DIR/probes/remove-conflict.go"

    pass "Typed SDK conflict probe compiled"
}

test_dependency_removal() {
    printf '\n=== Dependency Conflict and Forced Removal ===\n'

    build_conflict_probe

    create_fixture dependency
    create_dependency_container

    local directory="$WORK_DIR/fixtures/dependency"

    local image_id
    local container_id
    local container_name
    local reference

    image_id="$(cat "$directory/image-id.txt")"
    container_id="$(cat "$directory/container-id.txt")"
    container_name="$(cat "$directory/container-name.txt")"
    reference="$(cat "$directory/reference.txt")"

    # Request 8: Explicit force=false must preserve both resources.
    verify_dependency_fixture before-conflict

    execute_removal \
        dependency-conflict \
        "$reference" \
        -force=false

    assert_removal_error dependency-conflict 409

    assert_inventory_unchanged \
        "$directory/safety-before-conflict" \
        "$WORK_DIR/responses/dependency-conflict/after-remove"

    verify_dependency_fixture after-conflict

    assert_inventory_unchanged \
        "$directory/safety-before-conflict" \
        "$directory/safety-after-conflict"

    pass "Dependency conflict preserved image and container"

    # Request 9: Verify the typed Go SDK error contract.
    verify_dependency_fixture before-probe

    local probe_dir="$WORK_DIR/responses/dependency-conflict-typed"

    mkdir "$probe_dir"

    local rc=0

    sdk env SDK_REMOVE_NONCE="$NONCE" \
        "$WORK_DIR/bin/remove-conflict" \
        "$reference" \
        > "$probe_dir/remove.stdout" \
        2> "$probe_dir/remove.stderr" ||
        rc=$?

    printf '%s\n' "$rc" \
        > "$probe_dir/remove.exit-code"

    capture_inventory "$probe_dir/after-remove"

    cat "$probe_dir/remove.stdout"
    cat "$probe_dir/remove.stderr"

    [[ "$rc" -eq 0 ]] ||
        fail "Typed SDK conflict probe failed"

    jq -e \
        --arg reference "$reference" '
        .reference == $reference and
        .force == false and
        .status_code == 409 and
        .is_api_error == true and
        .is_conflict == true and
        .is_not_found == false and
        .zero_report == true and
        .passed == true
    ' "$probe_dir/remove.stdout" >/dev/null ||
        fail "Typed conflict evidence mismatch"

    assert_inventory_unchanged \
        "$directory/safety-before-probe" \
        "$probe_dir/after-remove"

    verify_dependency_fixture after-probe

    assert_inventory_unchanged \
        "$directory/safety-before-probe" \
        "$directory/safety-after-probe"

    pass "Typed SDK conflict error verified"

    # Request 10: Remove only the verified owned fixture resources.
    verify_dependency_fixture before-force

    [[ "$(cat "$directory/safety-before-force/removal-target.txt")" \
        == "$reference" ]] ||
        fail "Forced removal target mismatch"

    execute_removal \
        dependency-force \
        "$reference" \
        -force=true \
        -ignore=false \
        -lookup-manifest=false

    local final_dir="$WORK_DIR/responses/dependency-force/after-remove"

    local expected_deleted
    local expected_untagged

    expected_deleted="$(jq -cn \
        --arg id "$image_id" '[$id]')"

    expected_untagged="$(jq -cn \
        --arg reference "$reference" '[$reference]')"

    assert_removal_report \
        dependency-force \
        "$expected_deleted" \
        "$expected_untagged"

    assert_image_delta \
        "$directory/safety-before-force" \
        "$final_dir" \
        "" \
        "$image_id"

    assert_container_delta \
        "$directory/safety-before-force" \
        "$final_dir" \
        "" \
        "$container_id"

    assert_inventory_unchanged \
        "$WORK_DIR/baseline" \
        "$final_dir"

    assert_image_absent "$reference"
    assert_image_absent "$image_id"

    assert_container_absent "$container_name"
    assert_container_absent "$container_id"

    assert_image_present "$BASE_IMAGE"
    assert_image_present "$BASE_ID"

    pass "Exactly the owned dependency image removed"
    pass "Exactly the owned dependency container removed"
    pass "Original resource inventory restored"
    pass "Dependency removal tests (3/3)"
}

test_dependency_removal

assert_baseline_restored "$WORK_DIR/inventory/after-dependency"

pass "Native image removal tests completed (10/10)"

# Verify absence of a local manifest list.
assert_manifest_absent() {
    local reference="$1"
    local rc=0

    local_podman manifest exists "$reference" || rc=$?

    [[ "$rc" -eq 1 ]] ||
        fail "Manifest absence not confirmed: $reference"
}

# Verify ownership, contents and dependencies of an empty manifest.
verify_manifest_fixture() {
    local case_name="$1"
    local stage="$2"

    local fixture_dir="$WORK_DIR/fixtures/$case_name"
    local directory="$fixture_dir/$stage"

    mkdir -p "$directory"

    local image_id
    local reference
    local created_id

    image_id="$(cat "$fixture_dir/image-id.txt")"
    reference="$(cat "$fixture_dir/reference.txt")"
    created_id="$(cat "$fixture_dir/create.stdout")"
    created_id="${created_id#sha256:}"

    [[ "$case_name" == "manifest-false" ||
       "$case_name" == "manifest-true" ]] ||
        fail "Unexpected manifest fixture case"

    [[ "$reference" == "${PREFIX}:${case_name}" ]] ||
        fail "Unexpected manifest reference"

    [[ "$image_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Invalid manifest image ID"

    [[ "$created_id" == "$image_id" ]] ||
        fail "Manifest creation ID mismatch"

    [[ "$(cat "$fixture_dir/create.exit-code")" == "0" ]] ||
        fail "Manifest creation was not successful"

    if grep -Fxq "$image_id" \
        "$WORK_DIR/baseline/image-ids.txt"
    then
        fail "Manifest ID belongs to protected inventory"
    fi

    local_podman manifest exists "$reference" ||
        fail "Manifest reference does not exist"

    local_podman manifest exists "$image_id" ||
        fail "Manifest ID does not exist"

    local_podman manifest inspect "$reference" \
        > "$directory/manifest.json"

    local_podman manifest inspect "$image_id" \
        > "$directory/manifest-by-id.json"

    jq -e '
        type == "object" and
        .schemaVersion == 2 and
        (
            .mediaType ==
                "application/vnd.docker.distribution.manifest.list.v2+json"
            or
            .mediaType ==
                "application/vnd.oci.image.index.v1+json"
        ) and
        .manifests == []
    ' "$directory/manifest.json" >/dev/null ||
        fail "Expected an empty local manifest list"

    jq -eS . "$directory/manifest.json" \
        > "$directory/manifest-normalized.json"

    jq -eS . "$directory/manifest-by-id.json" \
        > "$directory/manifest-by-id-normalized.json"

    diff -u \
        "$directory/manifest-normalized.json" \
        "$directory/manifest-by-id-normalized.json" ||
        fail "Manifest reference and ID content mismatch"

    capture_inventory "$directory"

    assert_image_delta \
        "$WORK_DIR/baseline" \
        "$directory" \
        "$image_id" \
        ""

    assert_protected_inventory \
        "$directory" \
        "$image_id"

    jq -e \
        --arg id "$image_id" \
        --arg reference "$reference" '
        [
            .[] |
            select((.Id | sub("^sha256:"; "")) == $id)
        ] |
        length == 1 and
        (
            .[0] |
            .Names == [$reference] and
            (.ParentId // "") == ""
        )
    ' "$directory/images.json" >/dev/null ||
        fail "Manifest inventory identity mismatch"

    assert_no_children \
        "$image_id" \
        "$directory/images.json"

    local_podman ps \
        --all \
        --external \
        --no-trunc \
        --filter "ancestor=$image_id" \
        --format json \
        > "$directory/dependent-containers.json"

    jq -e '
        type == "array" and length == 0
    ' "$directory/dependent-containers.json" >/dev/null ||
        fail "Manifest has dependent containers"

    # Manifest presence is verified through manifest-specific checks.

    printf '%s\n' "$reference" \
        > "$directory/removal-target.txt"

    pass "Empty manifest identity verified: $case_name"
    pass "Manifest safety gate: $case_name ($stage)"
}

create_manifest_fixture() {
    local case_name="$1"

    [[ "$case_name" == "manifest-false" ||
       "$case_name" == "manifest-true" ]] ||
        fail "Invalid manifest fixture case"

    local reference="${PREFIX}:${case_name}"
    local directory="$WORK_DIR/fixtures/$case_name"

    mkdir "$directory"

    assert_baseline_restored "$directory/before-create"

    assert_image_absent "$reference"
    assert_manifest_absent "$reference"

    printf '%s\n' "$reference" \
        > "$directory/reference.txt"

    local rc=0

    local_podman manifest create "$reference" \
        > "$directory/create.stdout" \
        2> "$directory/create.stderr" ||
        rc=$?

    printf '%s\n' "$rc" \
        > "$directory/create.exit-code"

    [[ "$rc" -eq 0 ]] ||
        fail "Manifest creation failed"

    local image_id

    image_id="$(cat "$directory/create.stdout")"
    image_id="${image_id#sha256:}"

    [[ "$image_id" =~ ^[0-9a-f]{64}$ ]] ||
        fail "Manifest creation did not return a full ID"

    printf '%s\n' "$image_id" \
        > "$directory/image-id.txt"

    verify_manifest_fixture \
        "$case_name" \
        after-create

    jq -n \
        --arg case_name "$case_name" \
        --arg reference "$reference" \
        --arg image_id "$image_id" \
        --arg nonce "$NONCE" '
        {
            case: $case_name,
            reference: $reference,
            image_id: $image_id,
            nonce: $nonce,
            ownership_verified: true,
            empty_manifest: true,
            exact_inventory_delta: true,
            no_dependent_containers: true
        }
    ' > "$directory/result.json"

    pass "Manifest fixture created and verified: $case_name"
}

test_manifest_removal() {
    local lookup="$1"

    [[ "$lookup" == "true" || "$lookup" == "false" ]] ||
        fail "Invalid manifest lookup option"

    local case_name="manifest-$lookup"

    printf '\n=== Manifest Removal: lookupManifest=%s ===\n' \
        "$lookup"

    create_manifest_fixture "$case_name"

    local directory="$WORK_DIR/fixtures/$case_name"

    local image_id
    local reference

    image_id="$(cat "$directory/image-id.txt")"
    reference="$(cat "$directory/reference.txt")"

    verify_manifest_fixture \
        "$case_name" \
        safety-before-remove

    diff -u \
        "$directory/after-create/manifest-normalized.json" \
        "$directory/safety-before-remove/manifest-normalized.json" ||
        fail "Manifest content changed before removal"

    [[ "$(cat "$directory/safety-before-remove/removal-target.txt")" \
        == "$reference" ]] ||
        fail "Manifest removal target mismatch"

    execute_removal \
        "$case_name" \
        "$reference" \
        -force=false \
        -ignore=false \
        "-lookup-manifest=$lookup"

    local final_dir="$WORK_DIR/responses/$case_name/after-remove"

    local expected_deleted
    local expected_untagged

    expected_deleted="$(jq -cn \
        --arg id "$image_id" '[$id]')"

    expected_untagged="$(jq -cn \
        --arg reference "$reference" '[$reference]')"

    assert_removal_report \
        "$case_name" \
        "$expected_deleted" \
        "$expected_untagged"

    assert_image_delta \
        "$directory/safety-before-remove" \
        "$final_dir" \
        "" \
        "$image_id"

    assert_container_delta \
        "$directory/safety-before-remove" \
        "$final_dir" \
        "" \
        ""

    assert_inventory_unchanged \
        "$WORK_DIR/baseline" \
        "$final_dir"

    assert_manifest_absent "$reference"
    assert_manifest_absent "$image_id"

    assert_image_absent "$reference"
    assert_image_absent "$image_id"

    assert_image_present "$BASE_IMAGE"
    assert_image_present "$BASE_ID"

    pass "Manifest removal verified: lookupManifest=$lookup"
    pass "Original resource inventory restored"
}

# Requests 11 and 12: independent empty local manifest lists.
test_manifest_removal false
test_manifest_removal true

manifest_false_id="$(
    cat "$WORK_DIR/fixtures/manifest-false/image-id.txt"
)"

manifest_true_id="$(
    cat "$WORK_DIR/fixtures/manifest-true/image-id.txt"
)"

[[ "$manifest_false_id" != "$manifest_true_id" ]] ||
    fail "Manifest fixtures must have independent image identities"

diff -u \
    "$WORK_DIR/fixtures/manifest-false/after-create/manifest-normalized.json" \
    "$WORK_DIR/fixtures/manifest-true/after-create/manifest-normalized.json" ||
    fail "Manifest fixture contents differ"

assert_inventory_unchanged \
    "$WORK_DIR/responses/manifest-false/after-remove" \
    "$WORK_DIR/responses/manifest-true/after-remove"

pass "Independent manifest fixture IDs verified"
pass "Equivalent empty manifest contents verified"
pass "Equivalent final resource inventories verified"
pass "Manifest lookup removal tests (2/2)"

assert_baseline_restored "$WORK_DIR/inventory/after-manifest"

pass "Native image removal tests completed (12/12)"

# Verify the complete native image removal contract.
assert_final_acceptance() {
    local directory="$WORK_DIR/final"

    mkdir -p "$directory"

    local -a expected_requests=(
        by-name
        by-id
        missing-default
        missing-ignore-false
        missing-ignore-true
        multi-tag-first
        multi-tag-final
        dependency-conflict
        dependency-conflict-typed
        dependency-force
        manifest-false
        manifest-true
    )

    printf '%s\n' "${expected_requests[@]}" |
        sort > "$directory/expected-requests.txt"

    local response_dir

    for response_dir in "$WORK_DIR/responses/"*
    do
        case "${response_dir##*/}" in
            smoke-exists.stdout|smoke-exists.stderr|\
            smoke-inspect.stdout|smoke-inspect.stderr)
                [[ -f "$response_dir" && ! -L "$response_dir" ]] ||
                    fail "Invalid smoke test evidence entry"

                continue
                ;;
        esac

        [[ -d "$response_dir" && ! -L "$response_dir" ]] ||
            fail "Invalid response evidence entry"

        printf '%s\n' "${response_dir##*/}"
    done |
        sort > "$directory/actual-requests.txt"

    diff -u \
        "$directory/expected-requests.txt" \
        "$directory/actual-requests.txt" ||
        fail "Final request inventory mismatch"

    local successful=0
    local expected_not_found=0
    local expected_conflicts=0

    local request_name

    local -a report_files=()

    for request_name in "${expected_requests[@]}"
    do
        response_dir="$WORK_DIR/responses/$request_name"

        [[ -f "$response_dir/remove.exit-code" ]] ||
            fail "Missing request exit code: $request_name"

        case "$request_name" in
            missing-default|missing-ignore-false)
                assert_removal_error "$request_name" 404

                expected_not_found=$((expected_not_found + 1))
                ;;

            dependency-conflict)
                assert_removal_error "$request_name" 409

                expected_conflicts=$((expected_conflicts + 1))
                ;;

            dependency-conflict-typed)
                [[ "$(cat "$response_dir/remove.exit-code")" == "0" ]] ||
                    fail "Typed conflict probe failed"

                jq -e '
                    .status_code == 409 and
                    .is_api_error == true and
                    .is_conflict == true and
                    .is_not_found == false and
                    .zero_report == true and
                    .force == false and
                    .passed == true
                ' "$response_dir/remove.stdout" >/dev/null ||
                    fail "Typed conflict contract mismatch"

                expected_conflicts=$((expected_conflicts + 1))
                ;;

            *)
                [[ "$(cat "$response_dir/remove.exit-code")" == "0" ]] ||
                    fail "Unexpected request failure: $request_name"

                jq -se '
                    length == 1 and
                    (
                        .[0] |
                        type == "object" and
                        .ExitCode == 0 and
                        (.Errors // []) == [] and
                        ((.Deleted // []) | type == "array") and
                        ((.Untagged // []) | type == "array")
                    )
                ' "$response_dir/remove.stdout" >/dev/null ||
                    fail "Invalid final removal report: $request_name"

                report_files+=("$response_dir/remove.stdout")

                successful=$((successful + 1))
                ;;
        esac
    done

    [[ "$successful" -eq 8 ]] ||
        fail "Unexpected successful response count"

    [[ "$expected_not_found" -eq 2 ]] ||
        fail "Unexpected HTTP 404 count"

    [[ "$expected_conflicts" -eq 2 ]] ||
        fail "Unexpected HTTP 409 count"

    local case_name

    for case_name in \
        by-name \
        by-id \
        multi-tag \
        dependency \
        manifest-false \
        manifest-true
    do
        cat "$WORK_DIR/fixtures/$case_name/image-id.txt"
    done |
        sort > "$directory/expected-deleted-images.txt"

    jq -r '(.Deleted // [])[]' "${report_files[@]}" |
        sort > "$directory/reported-deleted-images.txt"

    diff -u \
        "$directory/expected-deleted-images.txt" \
        "$directory/reported-deleted-images.txt" ||
        fail "Aggregated deleted image report mismatch"

    [[ "$(wc -l < "$directory/expected-deleted-images.txt")" -eq 6 ]] ||
        fail "Unexpected fixture count"

    [[ "$(sort -u "$directory/expected-deleted-images.txt" | wc -l)" -eq 6 ]] ||
        fail "Duplicate fixture identities"

    pass "Exactly twelve request results verified"
    pass "Eight successful removal reports verified"
    pass "Two expected HTTP 404 responses verified"
    pass "Two expected HTTP 409 responses verified"
    pass "All six reported fixture image identities verified"

    assert_baseline_restored "$WORK_DIR/inventory/final"

    local image_count
    local container_count
    local volume_count

    image_count="$(wc -l < "$WORK_DIR/inventory/final/image-ids.txt")"

    container_count="$(wc -l < "$WORK_DIR/inventory/final/container-ids.txt")"

    volume_count="$(jq length "$WORK_DIR/inventory/final/volumes.json")"

    local api_version

    api_version="$(
        sed -n 's/^API version: //p' \
            "$WORK_DIR/responses/by-name/remove.stderr"
    )"

    [[ -n "$api_version" ]] ||
        fail "Missing negotiated API version"

    local_podman version > "$directory/podman-version.txt"

    go version > "$directory/go-version.txt"

    jq -n \
        --arg test "native-image-removal-roundtrip" \
        --arg nonce "$NONCE" \
        --arg api_version "$api_version" \
        --argjson successful "$successful" \
        --argjson not_found "$expected_not_found" \
        --argjson conflicts "$expected_conflicts" \
        --argjson images "$image_count" \
        --argjson containers "$container_count" \
        --argjson volumes "$volume_count" '
        {
            test: $test,
            nonce: $nonce,
            negotiated_api_version: $api_version,
            requests: {
                total: ($successful + $not_found + $conflicts),
                successful_responses: $successful,
                expected_error_responses: ($not_found + $conflicts),
                expected_http_404: $not_found,
                expected_http_409: $conflicts,
                unexpected_failures: 0
            },
            fixtures: {
                images_removed: 6,
                containers_removed: 1
            },
            inventory: {
                protected_images: $images,
                protected_containers: $containers,
                protected_volumes: $volumes,
                baseline_restored: true
            },
            scope: {
                manifest_lists: "empty-local",
                successful_http_status_directly_captured: false,
                atomic_safety_checks: false
            },
            passed: true
        }
    ' > "$directory/result.json"

    printf '\n=== Final Acceptance Result ===\n\n'

    cat "$directory/result.json"

    pass "Final native image removal acceptance"
}

assert_final_acceptance

COMPLETED=true

pass "Native image removal roundtrip completed successfully"
