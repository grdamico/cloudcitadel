# Sourced by run.sh in its private staging directory.
parent=sha256:5e15bdec2015fb13495b9385ff029dddee4e6fefe9bc1d6973803c79699d0e82
[[ $(docker image inspect "$parent" --format '{{.Id}}') == "$parent" ]]
lab="$src/../../infra/environments/lab"
fixture="$src/../../tests/infrastructure/emulator/identity"
path=registry.terraform.io/hashicorp/aws/6.74.0/linux_amd64
plugin=terraform-provider-aws_v6.74.0_x5
mirror=opt/provider-mirror/$path
mkdir -p "context/$mirror" context/opt/{terraform,fixture}
cp /usr/bin/terraform /usr/share/doc/terraform/LICENSE.txt context/opt/terraform/
cp "$lab/.terraform/providers/$path/"{"$plugin",LICENSE.txt} "context/$mirror/"
cp "$fixture/"{main.tf,offline.tfrc} "$lab/.terraform.lock.hcl" context/opt/fixture/
cp "$src/"{Dockerfile.terraform,phase_c.py,terraform_init.py} context/
# Authenticated file digests from verify_terraform.sh and reviewed fixture hashes.
(
cd context
sha256sum -c <<SUMS
dbfef0be43ba2117481be510d3b83a2d8cdfa6ae7ec69c5aeb04b3947956ff7e  opt/terraform/terraform
dc4cb9f6140970b69110d82e8f25545135965ae50f6761ddfd6cd7cf9452bfa9  opt/terraform/LICENSE.txt
61f7c36911b0deb184384413a86dbc80ad610689bb2a98ebb0771bf6a65c42dd  $mirror/$plugin
588768dc819dc773d6914c22df7de8932cc7899c24188f5b09b013d86457e115  $mirror/LICENSE.txt
e47c027be6f23ffd8d1e5eefe27803eabf8b12028569e92df26bebff2d396912  opt/fixture/.terraform.lock.hcl
788178b79dc8dffe977235b22a81a62fed455fa49d13cbdde10836323392ab97  opt/fixture/main.tf
b3771e05cf68ca2e089a2ee26e10372d989ddd14e341c883c7ff8220453137b4  opt/fixture/offline.tfrc
SUMS
)
# Keep a local alias for the original untagged B2 image across builds.
base_tag=localhost/cloudcitadel-exp02:b2-5e15bdec2015
if ! docker image inspect "$base_tag" >/dev/null 2>&1; then
    docker tag "$parent" "$base_tag"
fi
[[ $(docker image inspect "$base_tag" --format '{{.Id}}') == "$parent" ]]
grep -Fx "FROM $base_tag" context/Dockerfile.terraform
docker build --network=none --pull=false --platform linux/amd64 \
    -f context/Dockerfile.terraform --iidfile iid context
built=$(cat iid)
docker image inspect "$parent" "$built" | python3 -I -c '
import sys,json
base,child = json.load(sys.stdin)
layers=base["RootFS"]["Layers"]
if not layers or child["RootFS"]["Layers"][:len(layers)] != layers:
    sys.exit("Unexpected base image layers")'
