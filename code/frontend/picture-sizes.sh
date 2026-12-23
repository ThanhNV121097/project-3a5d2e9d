#!/bin/sh
# Smaller copies of every picture the site ships, for phones (src/lib/sizes.ts).
# Run by the Dockerfile after `npm run build`: picture-sizes.sh dist
#
# Each picture under dist/images/ gets <name>.w480.webp, .w720.webp,
# .w1080.webp and .w1600.webp (PICTURE_WIDTHS in src/lib/sizes.ts). One no wider than a size is copied at its own size, so every
# name srcset promises exists; a file vips cannot read is copied as it is
# (the browser reads a picture by its bytes, not its name). A copy that cannot
# be made never fails the build — the page then loads the picture itself.
set -u
dir="${1:-dist}/images"
[ -d "$dir" ] || exit 0
find "$dir" -type f \( -iname '*.webp' -o -iname '*.jpg' -o -iname '*.jpeg' -o -iname '*.png' \) \
  ! -name '*.w480.webp' ! -name '*.w720.webp' ! -name '*.w1080.webp' ! -name '*.w1600.webp' |
while IFS= read -r f; do
  base="${f%.*}"
  w=$(vipsheader -f width "$f" 2>/dev/null || echo 0)
  for size in 480 720 1080 1600; do
    out="$base.w$size.webp"
    if [ "$w" -gt "$size" ]; then
      vips thumbnail "$f" "$out[Q=78,strip]" "$size" --height 100000 --size down 2>/dev/null
    else
      vips copy "$f" "$out[Q=80,strip]" 2>/dev/null
    fi
    [ -s "$out" ] || cp "$f" "$out"
  done
done
exit 0
