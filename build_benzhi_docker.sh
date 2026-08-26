#!/usr/bin/env bash
# 构建评测镜像。用法：bash build_benzhi_docker.sh <镜像名> <平台>
# 默认镜像名 my-project，默认平台 linux/amd64。
set -euo pipefail

IMAGE_NAME="${1:-my-project}"
PLATFORM="${2:-linux/amd64}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

if ! command -v docker >/dev/null 2>&1; then
  echo "docker not found; 跳过镜像构建（仅生成代码，不构建 Docker 是本 skill 的约定）" >&2
  exit 0
fi

echo "building benzhi image ${IMAGE_NAME} for ${PLATFORM} ..."
docker build --platform "${PLATFORM}" -f benzhi.Dockerfile -t "${IMAGE_NAME}" .

echo ""
echo "✅ Docker image '${IMAGE_NAME}' built successfully!"
echo ""
echo "📋 Next steps (for testing):"
echo "  • Smoke test：docker run --rm ${IMAGE_NAME} --smoke-test"
echo "  • Start server：docker run --rm -P ${IMAGE_NAME} --addr :8080 --db ./muralpigment.db"
echo ""
