#!/bin/sh
# Run from the project root after make build.
set -eu
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
node scripts/protocol_vectors.mjs "$scratch/vectors"
diff -r protocol/testdata "$scratch/vectors"
bin/protocol-replay "$scratch/vectors/base.json" > "$scratch/replica-a.json"
bin/protocol-replay "$scratch/vectors/reordered.json" > "$scratch/replica-b.json"
cmp "$scratch/replica-a.json" "$scratch/replica-b.json"
bin/protocol-replay "$scratch/vectors/late.json" > "$scratch/replica-late.json"
for bad in tampered missing conflict private-cut future-cut calibration-invalid calibration-duplicate; do
    if bin/protocol-replay "$scratch/vectors/$bad.json" > /dev/null 2> "$scratch/error"; then
        printf 'Accepted invalid bundle %s\n' "$bad" >&2
        exit 1
    fi
    printf 'Rejected %s: %s\n' "$bad" "$(cat "$scratch/error")"
done
printf '{"Manifest":{},"Manifest":{},"Events":[]}' > "$scratch/duplicate.json"
if bin/protocol-replay "$scratch/duplicate.json" > /dev/null 2> "$scratch/error"; then
    printf 'Accepted duplicate JSON member\n' >&2
    exit 1
fi
grep -q 'duplicate JSON key' "$scratch/error"
node --input-type=module - "$scratch" <<'JS'
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
const dir = process.argv[2];
const read = (file) => JSON.parse(readFileSync(dir + "/" + file));
const a = read("replica-a.json"), late = read("replica-late.json");
const ids = read("vectors/ids.json");
assert.equal(a.Events.length, 4);
assert.deepEqual(a.Voices[ids.Before].Scores, []);
assert.deepEqual(a.Voices[ids.After].Scores, [{ Symbol: ids.Signal, Count: 1 }]);
assert.deepEqual(a.Voices[ids.After], late.Voices[ids.After]);
assert.equal(late.Voices[ids.Newer].Scores.length, 2);
console.log("Replicas match; previous voice is unchanged; future voice sees two symbols.");
JS

for variant in clock-slow clock-staggered clock-segmented voice-recent voice-origin meta-recovery calibration wide-proof; do
    bin/protocol-replay "$scratch/vectors/$variant.json" > "$scratch/variant.json"
    printf 'Accepted %s\n' "$variant"
done

bin/protocol-replay --verify-rotation "$scratch/vectors/rotation.json" > "$scratch/rotation.json"
if bin/protocol-replay --verify-rotation "$scratch/vectors/rotation-invalid.json" > /dev/null 2>&1; then
    printf 'Accepted a rotation without possession of the replacement key\n'
    exit 1
fi
printf 'Verified both key proofs and rejected the substituted signature\n'
