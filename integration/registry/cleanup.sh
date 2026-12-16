#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
RUNTIME_DIR="${SCRIPT_DIR}/.runtime"

REGISTRY_NAME="podkit-test-registry"
OWNER_LABEL="io.podkit.integration.registry"

if ! command -v podman >/dev/null 2>&1; then
    echo "Required command not found: podman" >&2
    exit 1
fi

if podman container exists "${REGISTRY_NAME}"; then
    owner="$(podman container inspect \
        --format "{{ index .Config.Labels \"${OWNER_LABEL}\" }}" \
        "${REGISTRY_NAME}")"

    if [[ "${owner}" != "true" ]]; then
        echo "Refusing to remove an unmanaged container." >&2
        exit 1
    fi

    echo "Removing registry container..."

    podman rm --force --volumes "${REGISTRY_NAME}"
else
    echo "Registry container does not exist."
fi

if [[ -d "${RUNTIME_DIR}" ]]; then
    echo "Removing generated registry files..."

    rm -rf -- "${RUNTIME_DIR}"
fi

echo "Registry cleanup completed."