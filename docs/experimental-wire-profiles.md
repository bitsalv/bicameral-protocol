# Experimental wire profiles

All profiles retain the bicameral/0.1 event domain. The manifest determines
the mind ID, timing, storage and optional evidence semantics. An installation
that does not support a profile must reject its manifest.

| Manifest version | Actor window | Event limit |
|---|---|---:|
| bicameral/0.1 | Seed-derived 3–5 seconds, shared epoch | 4096 |
| bicameral/0.1-slow | Seed-derived period multiplied by ten, shared epoch | 4096 |
| bicameral/0.1-staggered | Slow period, actor offset by member index | 4096 |
| bicameral/0.1-segmented | Slow period, shared epoch, segmented local storage | 8192 |

The seed is a signed 64-bit integer encoded big endian. Interpret the first
eight bytes of SHA-256 as an unsigned big-endian integer. Reduce modulo five.
The legacy period in milliseconds is 3000 plus 500 times that bucket. The
staggered offset in milliseconds is the floor of member index times period
divided by member count. Member order is ascending ID. Local beat numbers
are relative to each actor's epoch. A receiver must wait until the source
actor's window opens before importing its envelope. Cuts cite only strictly
earlier numbered beats.

## Manifest identity

The manifest ID is the lowercase hexadecimal SHA-256 of compact JSON.

```text
[Version,Seed,EpochUnixMS,PeriodMS,[[ID,Key],...],Edges]
```

For the segmented profile, append the string VoicePolicy when the policy
or evaluator key is set. Append EvaluatorKey if present. An empty policy
has an empty string placeholder when the evaluator key is set. This leaves
all legacy IDs and signatures intact.

- The empty policy counts all eligible traces by symbol ID.
- The recent policy excludes a trace when the beat difference exceeds 32.
- The origin policy counts each original symbol once and aggregates independent
  origins with the same label. The lexicographically first origin represents
  the label. Ties in support retain the ordinary ordering by origin ID.

## Outcome evidence

A segmented manifest may pin one Ed25519 public key for an independent
evaluator. The evaluator signs the compact array below. The action is
the earlier actor decision ID, a literal colon, and the task ID.

```text
["sensor-outcome/0.1",Action,Label,ConfidenceBP,MeasuredUnixMS]
```

A later decision by the same actor can embed the attestation. Include the
following array at the end of the canonical event body, after any meta/0.1
array. Every field participates in the actor signature.

```text
["outcome-evidence/0.1",Decision,Task,Action,Label,ConfidenceBP,MeasuredUnixMS,EvaluatorSignature]
```

Replay verifies both signatures and the historical voice. It rejects a
duplicate action or second outcome for the same earlier decision. Measurement
time must lie within the range of beats from the earlier decision through
the reporting decision. The local executor also verifies that the measurement
comes after dispatch and before task expiry. Replicas receive the referenced
decision and its prerequisites as part of selective replication.

Initial verified reliability is 5000 basis points. At each subsequent
verified outcome, the prior reliability offset from 5000 decays by 10%
per elapsed beat, with integer truncation toward zero. It then moves
toward 10000 if the historical leader matches the result, or toward zero
otherwise. The interpolation coefficient is confidence in basis points
divided by 40000. Replay updates verified reliability independently of
the inherited voice weight and reflection state.

## Conformance and limits

Run `make test` and `sh scripts/protocol_conformance.sh` to validate independent
Node vectors in Go. The vectors include the profile identities, outcome
dependency closure, changed evaluator text and duplicate outcomes. The
single-event verifier checks cryptographic authenticity. Replay checks causal
eligibility. Node and Go must agree on canonical bytes before a profile can
appear in a stable compatibility table.

Storage segmentation is local. No segment files or checkpoint index are sent
over the peer API. The peer exchanges event envelopes and their dependencies.
The total snapshot remains bounded at 32 MiB for the segmented profile.

## Single-key rotation proof

An offline proof links the old and successor manifests. Its JSON object has
`Previous`, `Successor`, `Actor`, `PreviousSignature` and
`SuccessorSignature` fields. Both embedded manifests must independently pass
manifest validation. The successor changes one actor's Ed25519 public key
and advances the epoch. All other fields, including member order, are fixed.

The two signatures are lowercase hex Ed25519 signatures of the compact JSON
array `["key-rotation/0.1", previousMind, successorMind, actor, role]`.
The old key uses the role string `"previous"` and the replacement key uses
`"successor"`. The previous and successor mind IDs are the ordinary
manifest digests. The proof is checked with
`bin/protocol-replay --verify-rotation FILE`. It is a provisioning record
outside either signed journal. Events retain their original manifest
binding and there is no automatic admission, reset or authority transfer
when a proof is verified.

See the [independently generated example](../protocol/testdata/rotation.json)
and [substituted signature vector](../protocol/testdata/rotation-invalid.json).

## Membership transition proof

The experimental offline membership proof has `Previous`, `Successor`,
`Approvals` and `Admissions`. A successor has a later epoch. It carries the
same clock profile, seed, voice policy and evaluator key. An existing actor
keeps its key. A new actor cannot take a key from the previous manifest.
Changing a retained actor's public key uses the separate rotation proof.

For each `Actor`, encode the compact JSON array
`["membership-transition/0.1", previousMind, successorMind, actor, role]`
and sign it with Ed25519. The role string is `"approve"` for a previous
member or `"admit"` for a new member. Both arrays are sorted by actor and
reject duplicate signers. A valid proof has more than two-thirds of the
previous manifest's actors approving and a possession signature from every
new member. A two-member group consequently needs both approvals.

Verify with `bin/protocol-replay --verify-membership PROOF.json`. This is a
candidate rule for peers that explicitly provision a new epoch. It signs
the exact same pair of manifest identities on every device. Peers still
need their own policy for competing successor proofs or unavailable keys.
Historical records stay in the previous ledger with their original mind ID.
Operators provision the successor and manage rollback locally.

See the [independently signed proof](../protocol/testdata/membership.json) and
the [live epoch swap](../evidence/krabb-membership-live.json).
