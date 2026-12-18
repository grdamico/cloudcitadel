#!/usr/bin/env bash
# Online preparation only. Never run inside the experiment container.
set -euo pipefail
umask 077
lab=$(cd "$(dirname "$0")/../../infra/environments/lab" && pwd)
work=$(mktemp -d /tmp/cloudcitadel-tf-verify.XXXXXXXX)
trap 'rm -rf -- "$work"' EXIT
cd "$work"
export GNUPGHOME="$work/keys"
mkdir keys
fingerprint=C874011F0AB405110D02105534365D9472D7468F
fetch() {
    curl -q --proto '=https' -fsS --max-time 300 "$1" -o "$2"
}
fetch https://www.hashicorp.com/.well-known/pgp-key.txt key.asc
gpg --no-options --batch --no-autostart --import key.asc
gpg --no-options --batch --no-autostart --with-colons --list-keys > keylist
awk -F: '$1=="pub"||$1=="sub"||$1=="fpr"{print $1,$2,$5,$6,$7,$10}' keylist
for spec in terraform:1.17.2 terraform-provider-aws:6.74.0; do
    name=${spec%:*}
    version=${spec#*:}
    url=https://releases.hashicorp.com/$name/$version
    sums=${name}_${version}_SHA256SUMS
    zip=${name}_${version}_linux_amd64.zip
    fetch "$url/$sums" "$sums"
    fetch "$url/$sums.sig" "$sums.sig"
    gpg --no-options --batch --no-autostart --status-fd 1 --verify "$sums.sig" "$sums" > status
    grep -E "^\\[GNUPG:\\] VALIDSIG .* $fingerprint$" status
    if grep -E 'BADSIG|ERRSIG|EXPSIG|EXPKEYSIG|REVKEYSIG|SIGEXPIRED' status; then exit 1; fi
    # KEYEXPIRED can also refer to unrelated retired subkeys in the bundle.
    signer=$(awk '$2=="VALIDSIG" {print $3}' status)
    for id in "$fingerprint" "$signer"; do
        awk -F: -v id="$id" -v now="$(date +%s)" '
            $1=="pub" || $1=="sub" {valid=($2 !~ /[erdi]/ && $7>now && $6<=now)}
            $1=="fpr" && $10==id && valid {matched++}
            END {exit (matched!=1)}' keylist
    done
    digest=$(awk -v file="$zip" '$2==file {print $1}' "$sums")
    printf "Selected %s %q\n" "$zip" "$digest"
    [[ $digest =~ ^[0-9a-f]{64}$ ]]
    if [[ $name == terraform-provider-aws ]]; then
        grep -F "zh:$digest" "$lab/.terraform.lock.hcl"
    fi
    fetch "$url/$zip" "$zip"
    echo "$digest  $zip" | sha256sum -c -
    sha256sum "$zip"
done
python3 -I - "$lab" <<'PY'
import base64, hashlib, sys, zipfile
from pathlib import Path
lab = Path(sys.argv[1])
provider = lab / ".terraform/providers/registry.terraform.io/hashicorp/aws/6.74.0/linux_amd64"
for archive in sorted(Path(".").glob("*.zip")):
    with zipfile.ZipFile(archive) as z:
        files = sorted(z.namelist())
        terraform = archive.name.startswith("terraform_")
        if files != ["LICENSE.txt", "terraform" if terraform else "terraform-provider-aws_v6.74.0_x5"]:
            sys.exit("Unexpected archive layout")
        h = hashlib.sha256()
        for name in files:
            with z.open(name) as stream:
                digest = hashlib.file_digest(stream, "sha256").hexdigest()
            print(name, digest)
            h.update(f"{digest}  {name}\n".encode())
            if terraform and name == "LICENSE.txt":
                continue
            with (Path("/usr/bin/terraform") if terraform else provider/name).open("rb") as stream:
                if hashlib.file_digest(stream, "sha256").hexdigest() != digest:
                    sys.exit("Local file differs from authenticated release")
        if not terraform:
            checksum = "h1:" + base64.b64encode(h.digest()).decode()
            if checksum not in (lab/".terraform.lock.hcl").read_text():
                sys.exit("Unpacked provider lock mismatch")
            print(checksum)
PY
