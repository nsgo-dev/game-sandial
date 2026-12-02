#!/bin/sh
# Renders the README banners into this directory. Needs Python 3 with Pillow,
# Google Chrome, cwebp and Xcode's Icon Composer.
set -e
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
python3 "$here/scene.py" "$tmp"
cp "$here/banner.html" "$tmp/"
ictool=${ICTOOL:-"/Applications/Xcode.app/Contents/Applications/Icon Composer.app/Contents/Executables/ictool"}
for r in light:Default dark:Dark; do
  "$ictool" "$here/../../assets/AppIcon.icon" --export-image --output-file "$tmp/icon-${r%%:*}.png" \
    --platform iOS --rendition "${r#*:}" --width 256 --height 256 --scale 1 --design-generation 27 >/dev/null
done
chrome=${CHROME:-"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
for lang in en zh; do
  for theme in light dark; do
    # Chrome can hang on exit after writing the shot, so wait for the file and stop it.
    "$chrome" --headless=new --disable-gpu --user-data-dir="$tmp/profile" --no-first-run --no-default-browser-check --hide-scrollbars --allow-file-access-from-files \
      --force-device-scale-factor=2 --window-size=1280,320 --default-background-color=00000000 \
      --screenshot="$tmp/$lang-$theme.png" "file://$tmp/banner.html?lang=$lang&theme=$theme" >/dev/null 2>&1 &
    i=0
    until [ -s "$tmp/$lang-$theme.png" ] || [ $i -ge 60 ]; do sleep 0.5; i=$((i + 1)); done
    sleep 1
    pkill -f "user-data-dir=$tmp/profile" || true
    cwebp -quiet -q 90 -alpha_q 100 -exact "$tmp/$lang-$theme.png" -o "$here/$lang-$theme.webp"
    if [ -n "$PREVIEW" ]; then cp "$tmp/$lang-$theme.png" "$PREVIEW/"; fi
  done
done
