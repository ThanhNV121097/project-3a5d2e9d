#!/bin/sh
# How wide each picture the site ships really is, for its srcset
# (src/lib/sizes.ts). Run by the Dockerfile BEFORE `npm run build`:
#   picture-widths.sh public src/picture-widths.json
# Writes {"/images/<path>": <width>, …}, and the heights the same way beside
# it (picture-heights.json in the same folder), so a cropped picture's width
# is known before it is fetched. A file vips cannot read is left out and
# loaded as itself. Never fails the build: an unwritable list leaves {}.
set -u
dir="${1:-public}/images"
out="${2:-src/picture-widths.json}"
tall="$(dirname "$out")/picture-heights.json"
[ -d "$dir" ] || { echo '{}' > "$out"; echo '{}' > "$tall"; exit 0; }
find "$dir" -type f \( -iname '*.webp' -o -iname '*.jpg' -o -iname '*.jpeg' -o -iname '*.png' \) |
while IFS= read -r f; do
  w=$(vipsheader -f width "$f" 2>/dev/null || echo 0)
  h=$(vipsheader -f height "$f" 2>/dev/null || echo 0)
  [ "$w" -gt 0 ] 2>/dev/null || continue
  [ "$h" -gt 0 ] 2>/dev/null || h=0
  rel="/images/${f#"$dir"/}"
  printf '%s\t%s\t%s\n' "$rel" "$w" "$h"
done > "$out.rows" || :
pick() {
  awk -F '\t' -v c="$1" 'BEGIN { printf "{" } $c > 0 {
    gsub(/\\/, "\\\\", $1); gsub(/"/, "\\\"", $1)
    printf "%s\"%s\": %d", (n++ ? ", " : ""), $1, $c
  } END { print "}" }' "$out.rows"
}
{ pick 2 > "$out.tmp" && mv "$out.tmp" "$out"; } || echo '{}' > "$out"
{ pick 3 > "$tall.tmp" && mv "$tall.tmp" "$tall"; } || echo '{}' > "$tall"
rm -f "$out.rows"
exit 0
