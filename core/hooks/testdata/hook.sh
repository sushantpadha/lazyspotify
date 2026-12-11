#!/bin/sh
# Appends argv and LS_* env to $HOOK_OUT.
echo "argv:$*" >> "$HOOK_OUT"
echo "env:$LS_TITLE|$LS_ARTIST|$LS_ALBUM|$LS_URI" >> "$HOOK_OUT"
