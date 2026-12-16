
#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

REGISTRY_ADDRESS="127.0.0.1:5000"
REGISTRY_USERNAME="podkit"
REGISTRY_PASSWORD="podkit-integration-test"
REGISTRY_NAME="podkit-test-registry"

BASE_IMAGE="docker.io/library/busybox:1.37"
MANIFEST_TYPE="application/vnd.oci.image.manifest.v1+json"

fail() {
    printf 'FAIL: %s\n' "$*" >&2
    exit 1
}

pass() {
    printf 'PASS: %s\n' "$*"
}

for command in go podman curl jq sha256sum tar cmp awk grep mktemp diff; do
    command -v "$command" >/dev/null 2>&1 ||
        fail "Required command not found: $command"
done

cd "$ROOT_DIR"

# Verify that the registry belongs to the integration fixture.
OWNER="$(podman inspect \
    --format '{{index .Config.Labels "io.podkit.integration.registry"}}' \
    "$REGISTRY_NAME")"

[[ "$OWNER" == "true" ]] ||
    fail "Registry is not managed by the integration fixture"

curl -fsS \
    --user "$REGISTRY_USERNAME:$REGISTRY_PASSWORD" \
    "http://$REGISTRY_ADDRESS/v2/" >/dev/null

BASE_ID="$(podman image inspect --format '{{.Id}}' "$BASE_IMAGE")"
BASE_PLATFORM="$(podman image inspect \
    --format '{{.Os}}/{{.Architecture}}' "$BASE_IMAGE")"

[[ "$BASE_PLATFORM" == "linux/amd64" ]] ||
    fail "Expected linux/amd64 base image"

NONCE="$(cat /proc/sys/kernel/random/uuid)"

SOURCE="localhost/podkit-build-roundtrip:$NONCE"
DESTINATION="$REGISTRY_ADDRESS/podkit/build-roundtrip:$NONCE"

WORK_DIR="$(mktemp -d "${TMPDIR:-/tmp}/podkit-build-roundtrip.XXXXXXXX")"

IMAGE_ID=""

assert_absent() {
    local reference="$1"
    local status=0

    podman image exists "$reference" || status=$?

    [[ "$status" -eq 1 ]] ||
        fail "Expected absent image: $reference (status $status)"
}

assert_base_unchanged() {
    local current_id

    current_id="$(podman image inspect \
        --format '{{.Id}}' "$BASE_IMAGE")"

    [[ "$current_id" == "$BASE_ID" ]] ||
        fail "Original base image changed"
}

remove_owned_image() {
    local id="$1"
    local reference="$2"

    [[ "$id" =~ ^[0-9a-f]{64}$ ]] || return 1
    [[ -n "$NONCE" && -n "$reference" ]] || return 1

    podman image inspect "$id" |
        jq -e \
            --arg nonce "$NONCE" \
            --arg reference "$reference" \
            '
                .[0].Labels["io.podkit.integration.roundtrip"] == "true" and
                .[0].Labels["io.podkit.integration.nonce"] == $nonce and
                .[0].RepoTags == [$reference]
            ' >/dev/null || return 1

    podman image rm --no-prune "$id"
}

cleanup() {
    local status=$?

    trap - EXIT

    if [[ "$status" -ne 0 ]]; then
        printf '\nRoundtrip failed with status %s\n' "$status" >&2
        printf 'Diagnostic files: %s\n' "$WORK_DIR" >&2
        printf 'Source: %s\n' "$SOURCE" >&2
        printf 'Destination: %s\n' "$DESTINATION" >&2
        printf 'Image ID: %s\n' "$IMAGE_ID" >&2
        exit "$status"
    fi

    rm -rf -- "$WORK_DIR"
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

mkdir -p "$WORK_DIR/context"
mkdir -p "$WORK_DIR/bin"
mkdir -p "$WORK_DIR/responses"

RESPONSES="$WORK_DIR/responses"

BUILD_BIN="$WORK_DIR/bin/image-build"
PUSH_BIN="$WORK_DIR/bin/image-push"
PULL_BIN="$WORK_DIR/bin/image-pull"

printf 'Podkit Build / Push / Pull Roundtrip\n'
printf 'Nonce: %s\n' "$NONCE"
printf 'Source: %s\n' "$SOURCE"
printf 'Destination: %s\n\n' "$DESTINATION"

assert_absent "$SOURCE"
assert_absent "$DESTINATION"

go build -o "$BUILD_BIN" ./examples/image-build
go build -o "$PUSH_BIN" ./examples/image-push
go build -o "$PULL_BIN" ./examples/image-pull

cat > "$WORK_DIR/context/Containerfile" <<'EOF'
FROM docker.io/library/busybox:1.37

ARG APP_VERSION=development
ARG BUILD_NONCE

LABEL io.podkit.integration.roundtrip="true"
LABEL io.podkit.integration.version="${APP_VERSION}"
LABEL io.podkit.integration.nonce="${BUILD_NONCE}"

ENV APP_ENV=production
ENV APP_PORT=8080

WORKDIR /app

COPY payload.txt /app/payload.txt

RUN printf '%s\n' "${APP_VERSION}" > /app/version.txt && \
    printf '%s\n' "${BUILD_NONCE}" > /app/nonce.txt && \
    cat /proc/sys/kernel/random/uuid > /app/build-id.txt

EXPOSE 8080/tcp

CMD ["cat", "/app/payload.txt", "/app/version.txt", "/app/nonce.txt", "/app/build-id.txt"]
EOF

printf 'Hello from Podkit Build Push Pull Roundtrip\n' \
    > "$WORK_DIR/context/payload.txt"

tar -C "$WORK_DIR/context" -cf "$WORK_DIR/context.tar" .

# A. Build the image through the native SDK.
printf '\n[A] Native image build\n'

env \
    -u REGISTRY_SERVER \
    -u REGISTRY_USERNAME \
    -u REGISTRY_PASSWORD \
    "$BUILD_BIN" \
    -file Containerfile \
    -tags "$SOURCE" \
    -build-arg "APP_VERSION=1.0.0" \
    -build-arg "BUILD_NONCE=$NONCE" \
    -label "io.podkit.integration.source=sdk-roundtrip" \
    -pull-policy never \
    -platform linux/amd64 \
    -format oci \
    -layers=true \
    -no-cache=true \
    -rm=true \
    -force-rm=true \
    -timeout 60s \
    "$WORK_DIR/context.tar" \
    > "$RESPONSES/build.stdout" \
    2> "$RESPONSES/build.stderr"

cat "$RESPONSES/build.stderr"

IMAGE_ID="$(cat "$RESPONSES/build.stdout")"

[[ "$IMAGE_ID" =~ ^[0-9a-f]{64}$ ]] ||
    fail "Invalid build image ID"

[[ "$(wc -l < "$RESPONSES/build.stdout")" -eq 1 ]] ||
    fail "Unexpected build stdout"

[[ "$(podman image inspect --format '{{.Id}}' "$SOURCE")" == "$IMAGE_ID" ]] ||
    fail "Build image ID mismatch"

podman image inspect "$SOURCE" > "$RESPONSES/before.json"

podman run \
    --rm \
    --pull=never \
    --network=none \
    "$SOURCE" > "$RESPONSES/runtime-before.txt"

BUILD_UUID="$(podman run \
    --rm \
    --pull=never \
    --network=none \
    "$SOURCE" cat /app/build-id.txt)"

[[ "$BUILD_UUID" =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]] ||
    fail "Invalid build UUID"

printf '%s\n' \
    "Hello from Podkit Build Push Pull Roundtrip" \
    "1.0.0" \
    "$NONCE" \
    "$BUILD_UUID" > "$RESPONSES/runtime-expected.txt"

cmp -s \
    "$RESPONSES/runtime-expected.txt" \
    "$RESPONSES/runtime-before.txt" ||
    fail "Unexpected initial runtime output"

pass "Native image build and runtime baseline"

# B. Push the image to the authenticated registry.
printf '\n[B] Authenticated image push\n'

REGISTRY_SERVER="$REGISTRY_ADDRESS" \
REGISTRY_USERNAME="$REGISTRY_USERNAME" \
REGISTRY_PASSWORD="$REGISTRY_PASSWORD" \
"$PUSH_BIN" \
    -format oci \
    -compression-format gzip \
    -tls-verify=false \
    -retry 0 \
    -timeout 60s \
    "$SOURCE" \
    "$DESTINATION" \
    > "$RESPONSES/push.stdout" \
    2> "$RESPONSES/push.stderr"

cat "$RESPONSES/push.stderr"

MANIFEST_DIGEST="$(cat "$RESPONSES/push.stdout")"

[[ "$MANIFEST_DIGEST" =~ ^sha256:[0-9a-f]{64}$ ]] ||
    fail "Invalid manifest digest"

[[ "$(wc -l < "$RESPONSES/push.stdout")" -eq 1 ]] ||
    fail "Unexpected push stdout"

pass "Authenticated image push"

# C. Validate registry content independently of the SDK.
printf '\n[C] Registry manifest validation\n'

REGISTRY_URL="http://$REGISTRY_ADDRESS/v2/podkit/build-roundtrip"
MANIFEST_URL="$REGISTRY_URL/manifests/$NONCE"

curl -fsS \
    --user "$REGISTRY_USERNAME:$REGISTRY_PASSWORD" \
    --header "Accept: $MANIFEST_TYPE" \
    --dump-header "$RESPONSES/manifest.headers" \
    --output "$RESPONSES/manifest.json" \
    "$MANIFEST_URL"

HEADER_DIGEST="$(awk '
    tolower($1) == "docker-content-digest:" {
        gsub(/\r/, "", $2)
        print $2
    }
' "$RESPONSES/manifest.headers")"

CALCULATED_DIGEST="sha256:$(sha256sum \
    "$RESPONSES/manifest.json" | awk '{print $1}')"

[[ "$MANIFEST_DIGEST" == "$HEADER_DIGEST" ]] ||
    fail "Registry header digest mismatch"

[[ "$MANIFEST_DIGEST" == "$CALCULATED_DIGEST" ]] ||
    fail "Registry manifest hash mismatch"

jq -e \
    --arg image_id "sha256:$IMAGE_ID" \
    --arg media_type "$MANIFEST_TYPE" \
    '
        .schemaVersion == 2 and
        .mediaType == $media_type and
        .config.digest == $image_id and
        (.layers | length) == 3 and
        all(
            .layers[];
            .mediaType == "application/vnd.oci.image.layer.v1.tar+gzip"
        )
    ' "$RESPONSES/manifest.json" >/dev/null ||
    fail "Unexpected OCI manifest"

CONFIG_DIGEST="$(jq -er '.config.digest' "$RESPONSES/manifest.json")"

curl -fsS \
    --user "$REGISTRY_USERNAME:$REGISTRY_PASSWORD" \
    --output "$RESPONSES/registry-config.json" \
    "$REGISTRY_URL/blobs/$CONFIG_DIGEST"

CALCULATED_CONFIG="sha256:$(sha256sum \
    "$RESPONSES/registry-config.json" | awk '{print $1}')"

[[ "$CALCULATED_CONFIG" == "sha256:$IMAGE_ID" ]] ||
    fail "Registry configuration hash mismatch"

jq -e \
    --arg nonce "$NONCE" \
    '
        .architecture == "amd64" and
        .os == "linux" and
        .config.WorkingDir == "/app" and
        (.config.Env | index("APP_ENV=production")) != null and
        (.config.Env | index("APP_PORT=8080")) != null and
        (.config.ExposedPorts | has("8080/tcp")) and
        .config.Labels["io.podkit.integration.roundtrip"] == "true" and
        .config.Labels["io.podkit.integration.version"] == "1.0.0" and
        .config.Labels["io.podkit.integration.nonce"] == $nonce and
        .config.Labels["io.podkit.integration.source"] == "sdk-roundtrip" and
        .config.Cmd == [
            "cat",
            "/app/payload.txt",
            "/app/version.txt",
            "/app/nonce.txt",
            "/app/build-id.txt"
        ]
    ' "$RESPONSES/registry-config.json" >/dev/null ||
    fail "Registry configuration mismatch"

LOCAL_ROOTFS="$(jq -ec '.[0].RootFS.Layers' "$RESPONSES/before.json")"
REGISTRY_ROOTFS="$(jq -ec '.rootfs.diff_ids' "$RESPONSES/registry-config.json")"

[[ "$LOCAL_ROOTFS" == "$REGISTRY_ROOTFS" ]] ||
    fail "Registry RootFS mismatch"

pass "Manifest, configuration and RootFS integrity"

# D. Remove only the image owned by this roundtrip.
printf '\n[D] Local image removal\n'

remove_owned_image "$IMAGE_ID" "$SOURCE" ||
    fail "Unable to remove owned source image"

assert_absent "$IMAGE_ID"
assert_absent "$SOURCE"
assert_absent "$DESTINATION"

assert_base_unchanged

curl -fsS \
    --user "$REGISTRY_USERNAME:$REGISTRY_PASSWORD" \
    --header "Accept: $MANIFEST_TYPE" \
    --output "$RESPONSES/manifest-after-removal.json" \
    "$MANIFEST_URL"

cmp -s \
    "$RESPONSES/manifest.json" \
    "$RESPONSES/manifest-after-removal.json" ||
    fail "Registry manifest changed after local removal"

pass "Local image removed; registry content preserved"

# E. Verify that missing and invalid credentials are rejected.
printf '\n[E] Negative authentication tests\n'

expect_auth_failure() {
    local name="$1"
    shift

    local status=0

    "$@" \
        "$PULL_BIN" \
        -policy always \
        -tls-verify=false \
        -retry 0 \
        -timeout 30s \
        "$DESTINATION" \
        > "$RESPONSES/$name.stdout" \
        2> "$RESPONSES/$name.stderr" || status=$?

    [[ "$status" -eq 125 ]] ||
        fail "$name: unexpected exit status $status"

    [[ ! -s "$RESPONSES/$name.stdout" ]] ||
        fail "$name: unexpected stdout"

    grep -Eqi 'authentication required|unauthorized|status 401' \
        "$RESPONSES/$name.stderr" ||
        fail "$name: expected authentication error"

    assert_absent "$DESTINATION"
    assert_absent "$IMAGE_ID"

    pass "$name rejected"
}

expect_auth_failure "missing-auth" \
    env \
    -u REGISTRY_SERVER \
    -u REGISTRY_USERNAME \
    -u REGISTRY_PASSWORD

expect_auth_failure "invalid-auth" \
    env \
    "REGISTRY_SERVER=$REGISTRY_ADDRESS" \
    "REGISTRY_USERNAME=$REGISTRY_USERNAME" \
    "REGISTRY_PASSWORD=invalid-password"

# F. Restore the image through the native SDK.
printf '\n[F] Authenticated image pull\n'

REGISTRY_SERVER="$REGISTRY_ADDRESS" \
REGISTRY_USERNAME="$REGISTRY_USERNAME" \
REGISTRY_PASSWORD="$REGISTRY_PASSWORD" \
"$PULL_BIN" \
    -policy always \
    -tls-verify=false \
    -retry 0 \
    -timeout 60s \
    "$DESTINATION" \
    > "$RESPONSES/pull.stdout" \
    2> "$RESPONSES/pull.stderr"

cat "$RESPONSES/pull.stderr"

PULLED_ID="$(cat "$RESPONSES/pull.stdout")"

[[ "$PULLED_ID" == "$IMAGE_ID" ]] ||
    fail "SDK pull image ID mismatch"

[[ "$(wc -l < "$RESPONSES/pull.stdout")" -eq 1 ]] ||
    fail "Unexpected pull stdout"

[[ "$(podman image inspect --format '{{.Id}}' "$DESTINATION")" == "$IMAGE_ID" ]] ||
    fail "Restored image ID mismatch"

assert_absent "$SOURCE"

pass "Original image identity restored"

# G. Compare image metadata and runtime behavior.
printf '\n[G] Metadata and runtime comparison\n'

podman image inspect "$DESTINATION" > "$RESPONSES/after.json"

normalize_metadata() {
    jq -eS '
        .[0] | {
            Id,
            Os,
            Architecture,
            Variant,
            Created,
            ManifestType,
            RootFS,
            Labels,
            Config,
            History
        }
    ' "$1"
}

normalize_metadata "$RESPONSES/before.json" \
    > "$RESPONSES/metadata-before.json"

normalize_metadata "$RESPONSES/after.json" \
    > "$RESPONSES/metadata-after.json"

diff -u \
    "$RESPONSES/metadata-before.json" \
    "$RESPONSES/metadata-after.json" ||
    fail "Image metadata mismatch"

PULLED_DIGEST="$(podman image inspect \
    --format '{{.Digest}}' "$DESTINATION")"

[[ "$PULLED_DIGEST" == "$MANIFEST_DIGEST" ]] ||
    fail "Restored manifest digest mismatch"

podman run \
    --rm \
    --pull=never \
    --network=none \
    "$DESTINATION" > "$RESPONSES/runtime-after.txt"

cmp -s \
    "$RESPONSES/runtime-before.txt" \
    "$RESPONSES/runtime-after.txt" ||
    fail "Runtime output mismatch"

ACTUAL_CONFIG="$(podman run \
    --rm \
    --pull=never \
    --network=none \
    "$DESTINATION" \
    sh -c 'printf "APP_ENV=%s\nAPP_PORT=%s\nWORKDIR=%s\n" \
        "$APP_ENV" "$APP_PORT" "$(pwd)"')"

EXPECTED_CONFIG="$(printf '%s\n' \
    'APP_ENV=production' \
    'APP_PORT=8080' \
    'WORKDIR=/app')"

[[ "$ACTUAL_CONFIG" == "$EXPECTED_CONFIG" ]] ||
    fail "Runtime configuration mismatch"

pass "Image metadata identical"
pass "Manifest digest preserved"
pass "Runtime output byte-for-byte identical"
pass "Runtime configuration preserved"

# H. Remove the restored image without touching unrelated images.
printf '\n[H] Targeted cleanup\n'

remove_owned_image "$IMAGE_ID" "$DESTINATION" ||
    fail "Unable to remove owned destination image"

assert_absent "$IMAGE_ID"
assert_absent "$SOURCE"
assert_absent "$DESTINATION"

assert_base_unchanged

pass "Targeted local cleanup"
pass "Original base image preserved"

printf '\n'
printf 'Image ID: %s\n' "$IMAGE_ID"
printf 'Manifest digest: %s\n' "$MANIFEST_DIGEST"
printf 'Build UUID: %s\n' "$BUILD_UUID"
printf '\n'

pass "Build / Push / Pull roundtrip completed"
