#!/usr/bin/env bash
# Synthetic, offline guard checks. No Docker executable is available to the child.
set -euo pipefail
runner=$(cd "$(dirname "$0")" && pwd)/run.sh
bin=$(mktemp -d)
trap 'rm -rf -- "$bin"' EXIT
for tool in dirname grep; do ln -s "$(command -v "$tool")" "$bin/$tool"; done
for key in AWS_PROFILE AWS_DEFAULT_PROFILE AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN \
    AWS_CONTAINER_CREDENTIALS_FULL_URI AWS_CONTAINER_CREDENTIALS_RELATIVE_URI AWS_WEB_IDENTITY_TOKEN_FILE \
    AWS_ROLE_ARN AWS_CONFIG_FILE AWS_SHARED_CREDENTIALS_FILE AWS_EC2_METADATA_DISABLED AWS_ENDPOINT_URL \
    TF_CLI_ARGS TF_CLI_ARGS_init TF_CLI_CONFIG_FILE TF_DATA_DIR TF_PLUGIN_CACHE_DIR TF_VAR_revision TF_WORKSPACE; do
    expected="Remove inherited AWS settings before bootstrap"
    if [[ $key == TF_* ]]; then expected="Reject inherited Terraform settings"; fi
    rc=0
    message=$(env -i PATH="$bin" "$key=synthetic" /bin/bash "$runner" --gateway 2>&1) || rc=$?
    [[ $rc == 1 && $message == "$expected" ]] || exit 1
    printf '%s rejected exit=%d\n' "$key" "$rc"
done
