#!/usr/bin/env sh
set -eu

platform="${1:-linux/amd64}"
image="garden-plot-service:benzhi-${platform#linux/}"
container="garden-plot-service-benzhi"

cleanup() {
  docker rm -f "$container" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker buildx build --platform "$platform" --load -f benzhi.Dockerfile -t "$image" .
docker run -d --name "$container" -p 8080:8080 "$image"
docker exec "$container" go build ./...
until docker exec "$container" wget -qO- http://localhost:8080/health | grep -q '"status":"ok"'; do
  sleep 1
done
docker exec "$container" wget -qO- --post-data='{"id":"container-member","name":"Container Gardener"}' --header='Content-Type: application/json' http://localhost:8080/members >/dev/null
echo "$platform verification passed"
