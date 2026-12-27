# Build and run the full Go test suite in Docker with Java 11.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
image="${IMAGE:-imposter-cli-tests}"
dockerfile="${repo_root}/test/Dockerfile"

if [[ -n "${DOCKER:-}" ]]; then
  docker_bin="${DOCKER}"
elif command -v docker >/dev/null 2>&1; then
  docker_bin="$(command -v docker)"
elif [[ -x "${HOME}/.docker/bin/docker" ]]; then
  docker_bin="${HOME}/.docker/bin/docker"
else
  echo "Error: Docker CLI not found; set DOCKER." >&2
  exit 1
fi

# Docker Desktop keeps its credential helper beside the CLI.
docker_desktop_bin="/Applications/Docker.app/Contents/Resources/bin"
if [[ -d "${docker_desktop_bin}" ]]; then
  export PATH="${docker_desktop_bin}:${PATH}"
fi

docker_host="${DOCKER_HOST:-}"
if [[ -z "${docker_host}" ]]; then
  docker_host="$("${docker_bin}" context inspect --format \
    '{{.Endpoints.docker.Host}}')"
fi
if [[ "${docker_host}" != unix://* ]]; then
  echo "Error: expected a Unix Docker socket, got ${docker_host}." >&2
  exit 1
fi
docker_socket="${docker_host#unix://}"
if [[ ! -S "${docker_socket}" ]]; then
  echo "Error: Docker socket not found: ${docker_socket}" >&2
  exit 1
fi

"${docker_bin}" build \
  --file "${dockerfile}" \
  --tag "${image}" \
  "${repo_root}"

"${docker_bin}" run \
  --rm \
  --network host \
  --volume "${docker_socket}:/var/run/docker.sock" \
  --volume "${repo_root}:${repo_root}" \
  --workdir "${repo_root}" \
  --env DOCKER_HOST=unix:///var/run/docker.sock \
  "${image}" \
  make test
