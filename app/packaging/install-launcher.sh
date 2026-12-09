#!/bin/sh
# Writes BlackBird Beauty's entry in the applications menu, after
# install.sh, which writes a plainer one: Italian names, keywords for the
# search, and the window's class, so that Plasma matches the window to it.
set -eu
app="$HOME/.local/sic-blackbird-beauty.app"
dir="$(dirname "$0")"
dst="${XDG_DATA_HOME:-$HOME/.local/share}/applications/sic-blackbird-beauty.desktop"
mkdir -p "$(dirname "$dst")"
sed "s|@APPDIR@|$app|g" "$dir/sic-blackbird-beauty.desktop" > "$dst"
if command -v desktop-file-validate >/dev/null 2>&1; then
	desktop-file-validate "$dst"
fi
if command -v kbuildsycoca6 >/dev/null 2>&1; then
	kbuildsycoca6 >/dev/null 2>&1 || true
fi
echo "Voce di menu: $dst"
