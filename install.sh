#!/usr/bin/env bash
set -e

REPO="Hongwei-name/zerok-cli"
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
  x86_64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *) echo "不支持的 CPU 架构: $ARCH"; exit 1 ;;
esac

ASSET="zerok_${OS}_${ARCH}"
INSTALL_DIR="$HOME/.local/bin"
TARGET="$INSTALL_DIR/zerok"

mkdir -p "$INSTALL_DIR"
echo "正在下载 $ASSET ..."
curl -fsSL "https://github.com/$REPO/releases/latest/download/$ASSET" -o "$TARGET"
chmod +x "$TARGET"

echo "安装完成：$TARGET"
if ! echo ":$PATH:" | grep -q ":$INSTALL_DIR:"; then
  echo "提示：请将 $INSTALL_DIR 加入你的 PATH（例如在 ~/.zshrc 或 ~/.bashrc 中添加）："
  echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
fi
"$TARGET" --version
