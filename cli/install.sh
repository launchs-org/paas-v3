#!/bin/sh
# launchs CLI(paas-v3)のインストールスクリプト。
# 使い方: curl -fsSL https://github.com/launchs-org/paas-v3/releases/latest/download/install.sh | sh
#   版を決めるとき: ... | LAUNCHS_VERSION=0.1.0 sh
#   場所を決めるとき: ... | LAUNCHS_INSTALL_DIR=$HOME/bin sh
#   取り先を替えるとき(試験): LAUNCHS_RELEASE_BASE=file:///path/to/dist
# GitHub Releases から、自分の OS 向けのバイナリを取り、チェックサムを確かめてから置く。
set -eu

repo="launchs-org/paas-v3"

case "$(uname -s)" in
  Linux) os="linux" ;;
  Darwin) os="darwin" ;;
  *) echo "このスクリプトは Linux と macOS 向けです。Windows は、リリースの zip を取ってください: https://github.com/${repo}/releases" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *) echo "対応していない CPU です: $(uname -m)" >&2; exit 1 ;;
esac

# 既定の版は、リリースのときに、この印がそのリリースの版に置き換わる(.github/workflows/cli-release.yml)。
default_version="__LAUNCHS_VERSION__"
case "$default_version" in __*) default_version="" ;; esac
version="${LAUNCHS_VERSION:-$default_version}"
if [ -n "${LAUNCHS_RELEASE_BASE:-}" ]; then
  base="$LAUNCHS_RELEASE_BASE"
elif [ -n "$version" ]; then
  base="https://github.com/${repo}/releases/download/cli-v${version}"
else
  echo "版を指定してください(例: LAUNCHS_VERSION=0.1.0)" >&2
  exit 1
fi

name="launchs-${os}-${arch}.tar.gz"
workdir="$(mktemp -d)"
trap 'rm -rf "$workdir"' EXIT

curl -fsSL "${base}/${name}" -o "${workdir}/${name}"
curl -fsSL "${base}/SHA256SUMS" -o "${workdir}/SHA256SUMS"

# チェックサムを確かめる(合わなければ置かない)。
expected="$(grep " ${name}\$" "${workdir}/SHA256SUMS" | awk '{print $1}')"
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "${workdir}/${name}" | awk '{print $1}')"
else
  actual="$(shasum -a 256 "${workdir}/${name}" | awk '{print $1}')"
fi
if [ -z "$expected" ] || [ "$expected" != "$actual" ]; then
  echo "チェックサムが合わないので、置きません" >&2
  exit 1
fi

tar -xzf "${workdir}/${name}" -C "$workdir"
install_dir="${LAUNCHS_INSTALL_DIR:-}"
if [ -z "$install_dir" ]; then
  if [ -w /usr/local/bin ]; then install_dir="/usr/local/bin"; else install_dir="${HOME}/.local/bin"; fi
fi
mkdir -p "$install_dir"
install -m 0755 "${workdir}/launchs" "${install_dir}/launchs"

echo "インストールしました: ${install_dir}/launchs"
case ":${PATH}:" in
  *":${install_dir}:"*) ;;
  *) echo "注意: ${install_dir} が PATH に入っていません" ;;
esac
echo "次は: launchs login https://<あなたの launchs>"
