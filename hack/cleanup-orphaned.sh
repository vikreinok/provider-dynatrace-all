#!/usr/bin/env bash
set -e

# Find any directory containing zz_generated.managed*.go without any *_types.go and delete it
for f in $(find . -name "zz_generated.managed*.go"); do
    d=$(dirname "$f")
    if [ -d "$d" ] && [ -z "$(find "$d" -maxdepth 1 -name "*_types.go")" ]; then
        rm -rf "$d"
    fi
done
