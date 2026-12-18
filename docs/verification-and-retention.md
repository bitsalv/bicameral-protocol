# Verification tasks and retention pilots

## Generate a check from disagreement

The optional mission input on a native grant enables one bounded action. An
agent first records its private judgment. If the unique neighborhood leader
disagrees, the local peer derives a task to recheck the sensor. The proposal cites
the voice and its cut, specifies one observation as the result, and has an
expiry. The agent can stage that task with bicameral_verify or proceed with
its available decisions. Only an exact signed decision linked to the frozen
view authorizes the local executor to retrieve the task.

The local operator socket supports native-task for dispatch and native-outcome
for receipt recording. Repeating the same observation returns the existing
receipt. A conflicting result is rejected. A later grant for the same actor
and mission sees the most recent earlier outcome. A signed pending task
suppresses duplicate prompts until the result or expiry.

The [live verification fixture](../evidence/krabb-native-verification-live.json)
records a model staging the generated task, a peer committing the decision and
an independent Node evaluator returning a signed sensor result. The stimulus
and result are controlled fixtures. The route has no autonomous general-purpose
executor.

## Signed outcome calibration

Pin an Ed25519 evaluator public key in the mission grant to enable
sensor-outcome/0.1. The evaluator signs the compact JSON array of domain,
action ID, label, confidence in basis points and measurement Unix milliseconds.
The peer verifies the signature and checks that the measurement falls between
dispatch and expiry. It rejects a mutated signed observation. One action
contributes at most once to reliability. Later grants for that evaluator use
only previous beats. The initial prior is 5000 basis points. Reliability
decays toward this prior, and verified agreement or disagreement with the
voice changes the score in either direction.

The experimental policy scales the model's presented voice weight by the
ratio of verified reliability to the neutral prior. The inherited symbol
weights and reflective frames are still governed by the signed mesh replay.
With a segmented manifest that pins the same evaluator key, the next native
decision can carry verified outcome evidence for an earlier local decision.
The event signature covers the referenced decision, task identifier and
evaluator attestation. Replay verifies the evaluator signature, the actor
and beat relationship, the historical voice and the single-use action.
Selective replication includes the original decision and its prerequisites.
Node-generated fixtures exercise acceptance, a changed evaluator statement and
duplicate evidence. In the [TLS replication run](../evidence/krabb-outcome-tls-replay.json),
two peer processes independently reconstructed 3750 basis points after a
signed sensor outcome contradicted the historical voice. The fixture uses
controlled decisions and does not invoke a model. Manifests without a pinned
evaluator keep outcomes local.
The controlled tests do not establish improvement on unseen tasks.

## Segmented storage

The opt-in bicameral/0.1-segmented manifest uses the same seed-derived slow
clock as bicameral/0.1-slow. It has a distinct mind ID and retains the existing
event body encoding. It accepts up to 8192 signed events under a 32 MiB
per-snapshot bound. The legacy profiles retain their original bounds.

A local index references content-addressed, immutable segments of 256
envelopes and holds the active tail. Replay verifies the segment digests,
the original event signatures and dependency graph. Index replacement is
atomic. The segment test crosses the legacy 4096-envelope boundary, reopens
the journal, compares with replay from the original envelopes and rejects a
corrupted segment. The peer reuses its last verified projection on reads
while the index and segment metadata match. Replacing the index or changing
a segment invalidates the reuse. Cold reopen and verification after a write
still process the complete journal, so their cost grows with retained
history. For segmented manifests, peers can both opt in to WideProofs in
their local network configurations. The authenticated request then permits a
complete dependency group above the legacy 64-envelope limit, bounded by the
segmented snapshot budget. The [live transport check](../evidence/krabb-segmented-wide-proof-live.json)
reconstructed a 66-envelope batch with 65 prerequisites on a separate peer.
On the Apple M5 test host, a synthetic maximum-size journal of 8192 signed
decisions took about 409 ms to reopen and verify, with 60.6 MB allocated per
operation. Repeated reads of the same verified snapshot took about 0.168 ms
and 13.1 kB allocated per operation. The
[benchmark](../evidence/segmented-load-benchmark.txt) uses three iterations per
path. It measures load and verification cost. Production peak memory, write
latency, storage compaction and power-loss recovery remain separate checks.


## Local scheduler

`scripts/krabb_native_swarm.py --actor-config FILE` runs one local actor
against an existing peer and Krabb home. Supply `actor`, `neighbor`,
`instance`, `manifest` and that actor's `observations` array. The optional
`slot_journal` must be a new file and receives one JSON line per slot. The
agent derives wake-ups from the shared manifest. Start one scheduler per actor.
The pilot consumes scheduled observations and stops when the input ends.

The standalone actor accepts optional `mission` and `evaluator_key` fields.
In mission mode it can stage the proposed verification before deciding. Each
line in its local slot journal contains the Krabb session for dispatching any
committed task through the operator socket. A sensor executor should persist
the returned action ID before measuring and submit an outcome with that ID.
The evaluator's signing key remains outside the agent home. The journal
contains local session identifiers and should be treated as operational data.

The shorter bicameral_deliberate path records the private judgment and exposes
the voice in one RPC. The peer persists the former before returning the latter.
The separate observe, judge and listen methods remain available for the
instrumented experiment.

The segmented manifest also accepts one opt-in voice policy at a time.
`recent` excludes traces older than 32 numbered beats in both local views and
replay. `origin` counts each symbol origin once and groups independent origins
by their label, using a stable representative. Several copies of the same
origin therefore add no support in this variant. Its result can still be
misleading when several independent origins share the same faulty evidence.
The model's bounded option to request a sensor check supplies an exploration
mechanism when observations disagree. Evaluate these policies in separate
runs before combining them.

`scripts/local_sensor_executor.py` can follow a local scheduler's slot journal,
retrieve a committed sensor task and submit a signed reading. It uses a separate
sensor fixture and an owner-only key, and saves the signed ticket under its
action ID before submitting it. The evaluator's independent readings must be
provided by the experiment. Keep evaluator truth outside both agent homes.

In the [two-turn native outcome run](../evidence/krabb-native-outcome-replay-live.json),
the second model turn carried the evaluator's signed statement into the mesh
record. The standalone Go replay accepted the bundle and reconstructed 6237
basis points of verified reliability. This fixture uses controlled sensor
inputs. The harness emitted its result before encountering a temporary-log
cleanup race. Test daemons now run in isolated process groups to clean up
their plugin children.

For a live local sensor feed, use `sensor_journal` and `slots` in the
standalone actor configuration in place of `observations`. Append one JSON
line per beat with `beat` and `observation`. The latter contains `Label`
and `ConfidenceBP`. The actor waits for this beat's reading for up to
`sensor_wait_ms` and emits a `no-observation` record if none arrives.
The model sees only the reading for its authorized turn.

Verify a stopped peer's complete backup before bringing it online with
`bin/protocol-replay --snapshot PATH_TO_MESH_JSON`. Keep the sibling
`.segments` directory beside the index. The command checks digests,
signatures and dependencies and prints the reconstructed projection.

## Executor recovery and native replay over TLS

In the [executor recovery test](../evidence/krabb-sensor-executor-recovery-live.json),
a live peer dispatched one committed task. While the peer was paused, the
executor persisted its signed evaluation and submission failed. After
restarting the peer, a new executor process submitted the byte-identical
ticket. Another restart of the executor produced no duplicate outcome, and
the input journal's missing-observation slot was accounted for. The action
selection in this failure fixture was scripted.

The [native-outcome transport test](../evidence/krabb-model-outcome-tls-live.json)
reused the signed records from the earlier live model run. An independent
Node verifier checked the original signatures. The peer transferred the
outcome and dependencies over mutual TLS, and both peers reconstructed
verified reliability of 6237 basis points. The transport rerun reused the
archived decisions and performed no new inference.

```sh
python3 scripts/mesh_sensor_recovery_live.py
python3 scripts/mesh_outcome_live.py --native-evidence evidence/krabb-native-outcome-replay-live.json
```

## Archive checkpoint

Stop the peer before creating or verifying a checkpoint. Store the JSON
checkpoint independently of the backup so that it can serve as the trusted
reference during recovery. The checkpoint fingerprints the replay projection,
actor heads, and the exact native grant files for the mesh. Keep those
files with the index and its referenced segments. The checkpoint contains
digests rather than grant contents. Verification performs full cryptographic
and causal replay and compares the resulting local state against the
checkpoint. This is a lossless backup feature. Checkpoints retain all signed
history and replay still processes that history.

```sh
bin/protocol-replay --create-checkpoint meshes/demo.json > demo.checkpoint.json
bin/protocol-replay --verify-checkpoint meshes/demo.json demo.checkpoint.json
```

The [live backup check](../evidence/krabb-peer-checkpoint-live.json) reopened
an actual peer journal after shutdown and rejected a copy with one native
grant file absent. The segmented regression also builds a checkpoint
past 4096 verified records.

A [write benchmark](../evidence/segmented-append-benchmark.txt) measured the
snapshot save from 8191 to 8192 signed events. The Apple M5 test host averaged
44.3 ms and 7.8 MB of allocations across three operations. Fixture setup and
the initial signing of those events are outside the timed section. Peak RSS
and sustained write throughput require a workload-level measurement.

## Source-attributed calibration

The replay projection also reports `SourceReliability` by observer and
originating actor in the evaluator context of the manifest. An eligible
outcome credits or debits the winning symbol's origin. With origin-aware
label aggregation it attributes one evaluation to each distinct actor
whose symbol supported that winning label. Echoes from the same origin
therefore contribute one evaluation. It records the last eligible beat
and evaluation count. The same integer neutral prior, decay and bounded
update apply independently per origin. Moving a report through another
agent does not move verified credit to that intermediary.

With two independently signed outcomes, a
[live TLS test](../evidence/krabb-source-calibration-live.json) reconstructed
3750 basis points for Bruno's earlier incorrect origin and 6250 for Carla's
correct origin. The test used a signed Node fixture and two real peers.
The agent's scoped view exposes the decayed scores. In the TLS run its
view at beat 5 exposed Bruno at 4090 basis points and Carla at 6125,
after decaying each score from its own last eligible beat. The projection is additive and preserves
the signed bytes, original symbol metaweights and published voice decoder. Separate policies and
held-out results are required to establish whether agents should use these
estimates to change their future decisions.

For a manifest with a pinned evaluator, pending feedback can be shown as
deliberation evidence. Its authority affects subsequent native views once a
signed record makes it eligible in replay. The frozen-authority condition
keeps the neutral trust value and withholds feedback-derived scores and
previous outcomes in model-facing views. The
[source calibration test](../evidence/krabb-source-calibration-live.json)
exercises that scoped view.
