#!/bin/sh
# Makes the tarball of the Go modules the spec builds with, offline:
#   sh packaging/make-vendor.sh [VERSION]
# → sic-blackbird-beauty-VERSION-vendor.tar.xz, to attach to the GitHub
# release vVERSION.
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
version="${1:-$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$root/app/mygo.json")}"
out="$root/sic-blackbird-beauty-$version-vendor.tar.xz"
cd "$root/app"
rm -rf vendor
go mod vendor
tar --sort=name --owner=0 --group=0 --numeric-owner --mtime=@0 \
	-cJf "$out" vendor
rm -rf vendor
echo "$out"
