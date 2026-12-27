#!/usr/bin/env bash
# Makes a talking head from a picture; see README.md.
set -euo pipefail

usage() {
  cat <<'EOF'
usage: ./make-head.sh <image> <name> [who]
       ./make-head.sh --portrait <portrait> <name>

Paints a front portrait of the character in the image with OpenAI (one paid
image), then makes the head out/<name>.zip from it. [who] says which character
is meant, e.g. "the troll on the bridge"; without it, the main character.

With --portrait the image already is a front portrait on white, and nothing is
painted or sent anywhere.
EOF
  exit "${1:-1}"
}

ready=false
case "${1:-}" in
  -h|--help) usage 0 ;;
  --portrait) ready=true; shift ;;
esac
if $ready; then [ $# -eq 2 ] || usage; else [ $# -eq 2 ] || [ $# -eq 3 ] || usage; fi

image=$1 name=$2 who=${3:-the main character}
[ -f "$image" ] || { echo "$image: no such file" >&2; exit 1; }
[[ $name =~ ^[A-Za-z0-9_-]+$ ]] || { echo "the name may have letters, digits, - and _ only" >&2; exit 1; }
image=$(cd "$(dirname "$image")" && pwd)/$(basename "$image")
cd "$(dirname "$0")"

if $ready; then
  portrait=$image
else
  portrait=portraits/$name.png
  if [ -e "$portrait" ]; then
    echo "$portrait exists already. Use it with --portrait, or delete it to have a new one painted." >&2
    exit 1
  fi
  echo "Painting a front portrait of $who ..."
  /usr/bin/python3 portrait.py "$image" "$portrait" "$who"
  echo "Portrait: $PWD/$portrait"
fi

echo "Making the head ..."
make --no-print-directory -s head PORTRAIT="$portrait" NAME="$name"
echo "Look at it with: make -C $PWD viewer"
