#!/bin/sh
# Run on a Mac with a Developer ID. Does not invent certificates.
set -e
BIN="${1:-dist/Folio-darwin-arm64}"
ID="${SIGN_ID:?set SIGN_ID to Developer ID Application: Name (TEAM)}"
codesign --force --options runtime --sign "$ID" "$BIN"
if [ -n "$NOTARY_PROFILE" ]; then
  ditto -c -k --keepParent "$BIN" /tmp/folio-sign.zip
  xcrun notarytool submit /tmp/folio-sign.zip --keychain-profile "$NOTARY_PROFILE" --wait
  xcrun stapler staple "$BIN" || true
fi
echo "signed $BIN"
