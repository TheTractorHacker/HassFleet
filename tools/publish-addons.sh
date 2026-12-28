#!/usr/bin/env bash
# Copies the connector app to the public app repository. Run it after a release:
# Home Assistant offers an update as soon as config.yaml there names a new
# version, so the image of that version must already be public.
#
# Only committed files of the release tag are copied, so nothing that happens to
# lie in the folder can end up in public. REF=<commit> takes another commit, for
# a change to the texts alone. SKIP_IMAGE_CHECK=1 publishes without looking;
# installing then fails until the image is public.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
public=${PUBLIC_REPO:-TheTractorHacker/hassfleet-addons}
image=thetractorhacker/hassfleet-connector
version=$(git -C "$root" show HEAD:hassfleet-connector/config.yaml | sed -n 's/^version: *"\([^"]*\)".*/\1/p')
[ -n "$version" ] || { echo "no version in hassfleet-connector/config.yaml" >&2; exit 1; }
ref=${REF:-v$version}
git -C "$root" rev-parse -q --verify "$ref^{commit}" >/dev/null ||
  { echo "there is no $ref here. Release $version first." >&2; exit 1; }

if [ "${SKIP_IMAGE_CHECK:-}" != 1 ]; then
  # Without signing in, the way a Home Assistant pulls it.
  token=$(curl -sS "https://ghcr.io/token?scope=repository:$image:pull" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
  curl -fsS -o /dev/null -H "Authorization: Bearer $token" \
    -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json' \
    "https://ghcr.io/v2/$image/manifests/$version" || {
    echo "ghcr.io/$image:$version cannot be pulled without signing in." >&2
    echo "Push the tag v$version, wait for the Release workflow, and make the package public." >&2
    exit 1
  }
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/src"
git -C "$root" archive "$ref" hassfleet-connector addons LICENSE THIRD_PARTY_NOTICES.md | tar -x -C "$work/src"
[ "$(sed -n 's/^version: *"\([^"]*\)".*/\1/p' "$work/src/hassfleet-connector/config.yaml")" = "$version" ] ||
  { echo "$ref holds another version than $version." >&2; exit 1; }
gh repo clone "$public" "$work/repo" -- -q
cd "$work/repo"
# The first publish finds an empty repository.
if git rev-parse -q --verify origin/main >/dev/null; then
  git checkout -qB main origin/main
else
  git symbolic-ref HEAD refs/heads/main
fi
rm -rf hassfleet-connector
cp -R "$work/src/hassfleet-connector" .
cp "$work/src/addons/README.md" "$work/src/addons/repository.yaml" "$work/src/LICENSE" "$work/src/THIRD_PARTY_NOTICES.md" .
git add -A
if git diff --cached --quiet; then
  echo "Nothing to publish."
  exit 0
fi
git -c user.name="$(git -C "$root" config user.name)" -c user.email="$(git -C "$root" config user.email)" \
  commit -qm "HassFleet Connector $version"
git push -q origin main
echo "Published $version to https://github.com/$public"
