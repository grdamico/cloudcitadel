#!/usr/bin/env bash
set -euo pipefail
umask 077
if [[ ${1:-} == --phase-c ]]; then
    for mode in checks timeout interrupt repeat; do
        bash "$0" "--offline-$mode"
    done
    exit 0
fi
case ${1:-} in
    "") mode=bootstrap ;;
    --terraform-init) mode=terraform ;;
    --terraform-regression) mode=regression ;;
    --gateway) mode=gateway ;;
    --vpc) mode=gateway; args_requested=vpc ;;
    --network) mode=gateway; args_requested=network ;;
    --terraform-negative) mode=gateway; args_requested=negative ;;
    --terraform-timeout) mode=gateway; args_requested=timeout ;;
    --terraform-interrupt) mode=gateway; args_requested=interrupt ;;
    --offline-checks|--offline-timeout|--offline-interrupt|--offline-repeat) mode=${1#--offline-} ;;
    *) exit 2 ;;
esac
src=$(cd "$(dirname "$0")" && pwd)
image=python@sha256:1284ed9f6807edb3fb05db99bce501971395b964ea445bc6d19d4eb5712ffeb6
if compgen -e | grep -E '^(TF_|TERRAFORM_|CHECKPOINT_)' >/dev/null; then
    echo "Reject inherited Terraform settings" >&2
    exit 1
fi
if compgen -e | grep -E '^AWS_' >/dev/null; then
    echo "Remove inherited AWS settings before bootstrap" >&2
    exit 1
fi
[[ $(docker context show) == default ]]
docker compose version
work=$(mktemp -d /tmp/cloudcitadel-session.XXXXXXXX)
cleanup() {
    local rc=$?
    if [[ -s "$work/cid" ]]; then
        local cid
        cid=$(cat "$work/cid")
        docker rm -f "$cid" >/dev/null || rc=1
        local remaining
        remaining=$(docker ps -aq --no-trunc --filter "id=$cid") || rc=1
        [[ -z "$remaining" ]] || rc=1
    fi
    rm -rf -- "$work" || rc=1
    [[ ! -e "$work" ]] || rc=1
    echo "session cleanup finished, exit $rc"
    exit "$rc"
}
trap cleanup EXIT
trap 'exit 1' INT TERM HUP
cd "$work"
unset DOCKER_CONTEXT DOCKER_HOST
export DOCKER_CONFIG="$work/docker"
mkdir "$DOCKER_CONFIG"
echo '{"auths":{"https://index.docker.io/v1/":{}}}' > "$DOCKER_CONFIG/config.json"
[[ $(docker info --format '{{.OSType}} {{.Architecture}} {{.MemoryLimit}} {{.SwapLimit}} {{.CPUCfsQuota}} {{.PidsLimit}}') == 'linux x86_64 true true true true' ]]
[[ $(docker network inspect none --format '{{.Driver}}') == null ]]
read -r cores memory <<<"$(docker info --format '{{.NCPU}} {{.MemTotal}}')"
(( cores >= 2 && memory >= 2147483648 ))
options=()
args=()
if [[ $mode == terraform ]]; then
    source "$src/terraform_image.sh"
elif [[ $mode == regression || $mode == gateway ]]; then
    built=sha256:ed0bdfcbcc892cb83364d1dcaf264b243aaec1b2bdb641fa3711f21e610c605f
    [[ $(docker image inspect "$built" --format '{{.Id}} {{.Os}}/{{.Architecture}}') == "$built linux/amd64" ]]
    if [[ $mode == gateway ]]; then
        if [[ ${1:-} != --gateway ]]; then args=("$args_requested"); fi
        parent=$built
        base_tag=localhost/cloudcitadel-exp03:phase-b-ed0bdfcbcc89
        if ! docker image inspect "$base_tag" >/dev/null 2>&1; then
            docker tag "$parent" "$base_tag"
        fi
        [[ $(docker image inspect "$base_tag" --format '{{.Id}}') == "$parent" ]]
        mkdir context
        cp "$src/"{Dockerfile.gateway,gateway.py,terraform_init.py,negative.py,vpc.py} context/
        cp "$src/../../tests/infrastructure/emulator/internet-gateway/main.tf" context/
        cp "$src/../../tests/infrastructure/emulator/vpc/main.tf" context/vpc.tf
        if [[ ${args_requested:-} == network ]]; then
            cp "$src/network.py" context/
            cp "$src/../../tests/infrastructure/emulator/network/main.tf" context/network.tf
            mkdir context/network
            for file in "$src/../../infra/modules/network/"*.tf; do
                cp "$file" "context/network/module-${file##*/}"
            done
            printf "%s\n" "COPY --chmod=0444 network.py network.tf /" "COPY --chmod=0444 network/*.tf /" >> context/Dockerfile.gateway
        fi
        grep -Fx "FROM $base_tag" context/Dockerfile.gateway
        docker build --network=none --pull=false --platform linux/amd64 \
            -f context/Dockerfile.gateway --iidfile iid context
        built=$(cat iid)
        docker image inspect "$parent" "$built" | python3 -I -c '
import sys,json
base,child = json.load(sys.stdin)
layers=base["RootFS"]["Layers"]
if not layers or child["RootFS"]["Layers"][:len(layers)] != layers:
    sys.exit("Unexpected base image layers")'
    fi
elif [[ $mode == bootstrap ]]; then
    df -Pk . | awk 'NR==2 {exit ($4 < 5242880)}'
    if ! docker image inspect "$image" >/dev/null 2>&1; then
        docker pull --platform linux/amd64 "$image"
    fi
    [[ $(docker image inspect "$image" --format '{{.Os}}/{{.Architecture}}') == linux/amd64 ]]
    docker image inspect "$image" --format '{{json .RepoDigests}}' | grep -F "$image"

    export GNUPGHOME="$work/keys"
    mkdir "$GNUPGHOME"
    base=https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS
    pkg=aws-emulator_1.0.1285-1_amd64.deb
    curl -q --proto '=https' -fsS --max-time 60 https://downloads.aws.com/keys/gpg/current.asc -o publisher.asc
    gpg --no-options --batch --no-autostart --with-colons --show-keys publisher.asc > keyinfo
    awk -F: '$1=="pub"{n++;p=1} $1=="fpr"&&p{print $10;p=0;if($10=="98BCF336A3BE53B734E967C52E5BF49BD940F624")ok++}END{exit !(n==1&&ok==1)}' keyinfo
    gpg --no-options --batch --no-autostart --import publisher.asc
    curl -q --proto '=https' -fsS --max-time 60 "$base/$pkg.sig" -o "$pkg.sig"
    curl -q --proto '=https' -fsS --max-time 300 "$base/$pkg" -D headers -o "$pkg"
    grep -Ei 'HTTP/|content-length|checksum|digest' headers
    echo "af75aea3be35ff8ea297215638c5abbbf6dfd3f1a387a33934ddfa9457f00db3  $pkg" | sha256sum -c -
    gpg --no-options --batch --no-autostart --status-fd 1 --verify "$pkg.sig" "$pkg" > status
    grep -E "GOODSIG|VALIDSIG" status
    grep -Eq 'VALIDSIG .* 98BCF336A3BE53B734E967C52E5BF49BD940F624$' status
    if grep -Eq 'BADSIG|ERRSIG|EXPSIG|EXPKEYSIG|REVKEYSIG|KEYEXPIRED|SIGEXPIRED' status; then exit 1; fi
    dpkg-deb -f "$pkg" Package Version Architecture Depends Maintainer
    test "$(dpkg-deb -f "$pkg" Package)" = aws-emulator
    test "$(dpkg-deb -f "$pkg" Version)" = 1.0.1285-1
    test "$(dpkg-deb -f "$pkg" Architecture)" = amd64

    mkdir context
    dpkg-deb -x "$pkg" context
    test -s context/opt/aws-emulator/THIRD_PARTY_LICENSES
    cp "$src"/{Dockerfile,probe.py} context/
    grep -Fx "FROM $image" context/Dockerfile
    docker build --platform linux/amd64 --network=none --pull=false --iidfile iid context
    built=$(cat iid)
else
    built=sha256:5e15bdec2015fb13495b9385ff029dddee4e6fefe9bc1d6973803c79699d0e82
    options=(-i --entrypoint /usr/local/bin/python3 --env AWS_ENDPOINT_URL=https://127.0.0.1:9297)
    args=(-IBu - "$mode")
fi
docker image inspect "$built" --format 'image {{.Id}} bytes {{.Size}}'
docker create --pull=never "${options[@]}" --cidfile "$work/cid" --network none --read-only --user 65532:65532 \
    --cap-drop ALL --security-opt no-new-privileges=true --pids-limit 128 \
    --cpus 2 --memory 2g --memory-swap 2g --restart=no --log-driver none \
    --tmpfs /tmp:rw,noexec,nosuid,nodev,size=64m,mode=1777 \
    --env HOME=/tmp/session --env AWS_EC2_METADATA_DISABLED=true \
    --env EMULATOR_TELEMETRY=off "$built" "${args[@]}" >/dev/null
cid=$(cat cid)
docker inspect "$cid" | MODE="$mode" python3 -I -c '
import json,os,sys
item, = json.load(sys.stdin)
h,c = item["HostConfig"],item["Config"]
if os.environ["MODE"] == "gateway" and c["Entrypoint"] != ["/usr/local/bin/python3", "-IBu", "/gateway.py"]:
    sys.exit("Wrong lifecycle entrypoint")
expected = dict(NetworkMode="none", ReadonlyRootfs=True, Privileged=False,
                NanoCpus=2000000000, Memory=2147483648, MemorySwap=2147483648,
                PidsLimit=128, CapDrop=["ALL"], SecurityOpt=["no-new-privileges=true"])
for k,v in expected.items():
    if h[k] != v: sys.exit("Unexpected " + k)
if (c["User"] != "65532:65532" or h["PortBindings"] or h["PublishAllPorts"]
    or h["Binds"] or h["CapAdd"] or any(m["Type"]!="tmpfs" for m in item["Mounts"])
    or list(h["Tmpfs"]) != ["/tmp"] or h["PidMode"]=="host" or h["IpcMode"]=="host"):
    sys.exit("Unexpected runtime configuration")
for setting in c["Env"]:
    key = setting.partition("=")[0].upper()
    if os.environ["MODE"] != "bootstrap" and setting=="AWS_ENDPOINT_URL=https://127.0.0.1:9297":
        continue
    if key.endswith("_PROXY") or (key.startswith("AWS_") and setting!="AWS_EC2_METADATA_DISABLED=true"):
        sys.exit("Unexpected runtime environment")
print("container controls verified")
'
if [[ $mode == gateway ]]; then
    rc=0
    timeout --kill-after=5s 600s docker start -a "$cid" || rc=$?
    docker inspect "$cid" --format 'lifecycle exit={{.State.ExitCode}} OOM={{.State.OOMKilled}}'
    if (( rc != 0 )); then exit "$rc"; fi
elif [[ $mode == terraform || $mode == regression ]]; then
    timeout --kill-after=5s 600s docker start -a "$cid"
elif [[ $mode == bootstrap ]]; then
    timeout --kill-after=5s 120s docker start -a "$cid"
elif [[ $mode == timeout || $mode == interrupt ]]; then
    timeout --kill-after=5s 40s docker start -ai "$cid" < "$src/phase_c.py" > progress &
    client=$!
    for ((i=0;i<350;i++)); do
        if grep -qs '^C10 ready$' progress; then break; fi
        kill -0 "$client" || break
        sleep 0.1
    done
    cat progress
    grep -q '^C10 ready$' progress
    if [[ $mode == interrupt ]]; then
        docker kill --signal KILL "$cid" >/dev/null
        wait "$client" || true
        [[ $(docker inspect "$cid" --format '{{.State.ExitCode}} {{.State.OOMKilled}}') == '137 false' ]]
    else
        rc=0
        wait "$client" || rc=$?
        [[ $rc == 124 ]]
    fi
    echo "C10 $mode observed"
    exit 0
else
    timeout --kill-after=5s 120s docker start -ai "$cid" < "$src/phase_c.py"
fi
[[ $(docker inspect "$cid" --format '{{.State.ExitCode}} {{.State.OOMKilled}}') == '0 false' ]]
