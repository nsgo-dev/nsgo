#!/bin/bash
# Builds the gallery's release for the primary non-Apple targets and checks that each binary links encoding/json without JSON v2 (GOEXPERIMENT=nojsonv2, cmd/nsgo/build.go), which only a release does and no test or vet but mini programs' builds, so what that breaks shows before a release. check.yml's Build and vet runs it in the merge queue and test.yml's test job for all-jobs; it uses $NSGO, the tool a job built, or go tool nsgo.
set -euo pipefail

out="${RUNNER_TEMP:-$(mktemp -d)}/gallery-release"
nsgo=(go tool nsgo)
if [ -n "${NSGO:-}" ]; then
	nsgo=("$NSGO")
fi
cd examples/gallery
"${nsgo[@]}" build -target linux_x64,windows_x64,android_arm64 -installers=false -open=false -output "$out"
unzip -q -o "$out"/Gallery-*-android_arm64/Gallery.apk lib/arm64-v8a/libnsgo.so -d "$out/apk"
for bin in "$out"/Gallery-*-linux_x64/Gallery "$out"/Gallery-*-windows_x64/Gallery.exe "$out"/apk/lib/arm64-v8a/libnsgo.so; do
	if ! grep -q 'GOEXPERIMENT=.*nojsonv2' <<<"$(go version -m "$bin")"; then
		echo "::error::$bin did not link with GOEXPERIMENT=nojsonv2."
		exit 1
	fi
done
echo "Each release binary links encoding/json without JSON v2."
