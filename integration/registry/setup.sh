#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
RUNTIME_DIR="${SCRIPT_DIR}/.runtime"
AUTH_DIR="${RUNTIME_DIR}/auth"

REGISTRY_NAME="podkit-test-registry"
REGISTRY_IMAGE="docker.io/library/registry:2"
HTPASSWD_IMAGE="docker.io/library/httpd:2.4-alpine"

REGISTRY_HOST="127.0.0.1"
REGISTRY_PORT="5000"
REGISTRY_ADDRESS="${REGISTRY_HOST}:${REGISTRY_PORT}"

REGISTRY_USERNAME="podkit"
REGISTRY_PASSWORD="podkit-integration-test"

OWNER_LABEL="io.podkit.integration.registry"

for command in podman curl; do
    if ! command -v "${command}" >/dev/null 2>&1; then
        echo "Required command not found: ${command}" >&2
        exit 1
    fi
done

if podman container exists "${REGISTRY_NAME}"; then
    echo "Container ${REGISTRY_NAME} already exists." >&2
    echo "Run cleanup.sh before creating a new registry." >&2
    exit 1
fi

umask 077

mkdir -p "${AUTH_DIR}"

echo "Generating registry authentication..."

podman run --rm \
    --entrypoint htpasswd \
    "${HTPASSWD_IMAGE}" \
    -Bbn "${REGISTRY_USERNAME}" "${REGISTRY_PASSWORD}" \
    > "${AUTH_DIR}/htpasswd"

chmod 600 "${AUTH_DIR}/htpasswd"

echo "Starting local registry..."

podman run -d \
    --name "${REGISTRY_NAME}" \
    --label "${OWNER_LABEL}=true" \
    --publish "${REGISTRY_ADDRESS}:5000" \
    --env REGISTRY_AUTH=htpasswd \
    --env REGISTRY_AUTH_HTPASSWD_REALM="Podkit Integration Registry" \
    --env REGISTRY_AUTH_HTPASSWD_PATH=/auth/htpasswd \
    --env REGISTRY_STORAGE_FILESYSTEM_ROOTDIRECTORY=/var/lib/registry \
    --volume "${AUTH_DIR}:/auth:ro,Z" \
    "${REGISTRY_IMAGE}"

echo "Waiting for registry readiness..."

ready=false

for ((attempt = 1; attempt <= 30; attempt++)); do
    if curl \
        --silent \
        --fail \
        --max-time 2 \
        --user "${REGISTRY_USERNAME}:${REGISTRY_PASSWORD}" \
        "http://${REGISTRY_ADDRESS}/v2/" \
        >/dev/null 2>&1; then

        ready=true
        break
    fi

    sleep 1
done

if [[ "${ready}" != "true" ]]; then
    echo "Registry did not become ready." >&2
    podman logs "${REGISTRY_NAME}" >&2 || true
    exit 1
fi

echo
echo "Registry is ready."
echo
echo "Container: ${REGISTRY_NAME}"
echo "Address:   ${REGISTRY_ADDRESS}"
echo "Username:  ${REGISTRY_USERNAME}"
echo "Password:  ${REGISTRY_PASSWORD}"
echo "TLS:       disabled (local testing only)"
echo
echo "Endpoint:  http://${REGISTRY_ADDRESS}/v2/"