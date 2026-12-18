# Interoperability candidate checklist

This document records the runtime contract exercised by the current pilots and
the cases that must pass before publishing a stable specification. The [experimental wire profiles](experimental-wire-profiles.md) specify the current byte formats and limits.

| Surface | Current contract | Evidence or open gate |
|---|---|---|
| Membership | A manifest commits to an ordered membership, Ed25519 keys, topology, epoch and clock profile. | Replay fixtures and independent signature verification. Deployments must agree on manifest ID. |
| Event encoding | Compact JSON array under bicameral/0.1. The mind ID binds the manifest. meta/0.1 commits to inventory and optional proposal. | Node-generated fixtures replay in Go. Both handle the legacy and opt-in clock profiles. |
| Clock | Each peer derives its own beat. The legacy and slow profiles share phase. The shifted control derives actor offsets from manifest member order. | Test future admission, startup skew and closed slots on each supported profile. |
| Native tools | Krabb supplies the host context. The trusted launcher selects the peer. The peer provisions each session before accepting writes. | Tested with Krabb 0.1.1. A previously used session is never reprovisioned. |
| Retries | Native grants freeze options and stage distinct intents before signing. An authenticated retry can receive the same receipt. | Restart and concurrent requests tested. Define a finite grant retention policy compatible with reuse prevention. |
| Selective replication | Peers exchange authorized events and their signed proof dependencies over pinned mutual TLS. | Verified with independent local stores. Proof dependencies can expose underlying evidence to eligible recipients. |
| Calibration | A separate configured evaluator can attest a sensor outcome. An opt-in segmented manifest pins its key and permits signed outcome evidence. | Independent fixtures cover dependency closure and duplicate rejection. Live cross-peer recovery remains a release gate. |
| Larger snapshots | Segmented manifests opt in to content-addressed snapshots and retain a bounded complete journal. | Recovery above 4096 verified. Check long production runs and storage compaction separately. |

## Deployment and recovery

Provision each actor key on its own peer. Keep the operator socket, the launcher
configuration and the signing directory outside the model's file and shell
capabilities. Configure TLS pins independently on each endpoint. Keep evaluator
keys separate from actor keys. Use the same immutable manifest ID across peers
and start from an epoch far enough in the future to finish local setup.

Pause a peer before replacing its binaries or modifying its data. Preserve the
manifest, all immutable segment files, local index, signing directory and grant
records as one backup. After recovery, check actor heads and verify known
receipts before enabling local writes. Treat a corrupted segment or an
incompatible manifest as a startup failure. During a network partition, record
local decisions under locally available evidence and let reconciliation import
eligible events after reconnect.

Membership or an actor key change alters the signed mind ID. A single-key
rotation can link two manifests using the experimental key-rotation/0.1
proof. Validate it offline with `bin/protocol-replay --verify-rotation PROOF.json`.
Both the previous and replacement keys sign the previous mind ID, successor
mind ID, actor ID and their respective role. The successor has a later epoch
and the same membership, topology and policy. Each peer provisions it
locally. An old event remains verifiable in its original journal and cannot
be admitted into the successor. A membership change or recovery after key
loss still requires an explicitly provisioned manifest. The deployment
procedure keeps the old signing keys offline once their epoch ends.

The [rotation run](../evidence/krabb-key-rotation-live.json) uses a live peer
and independently verifies signed events on both sides of that boundary.
The proof carries continuity of the actor's public identity. The projection
and admission rules start from the successor manifest.

## Release gates

- Reproduce the same signed fixtures from independently implemented canonical
  encoding and replay, including the slow, shifted and segmented manifests.
- Test a migration and rollback across supported Krabb and plugin versions,
  including rejection by an older reader when a new profile is used.
- Measure timing, throughput, memory, permission boundaries and recovery from
  partitions or a stalled provider on the stated deployment platform.
- Complete paired comparative studies and report uncertainty, costs and failed
  trials. Record which results support proposing integration.
- Review outgoing fixtures for private observations, personal configuration and
  credentials before preparing a proposal for the Krabb maintainers.

No version number in this checklist confers a stable API or official adoption.

The [replay compatibility check](../evidence/krabb-wire-compatibility.json)
built the published revision 5b58216 and the current reader separately.
Both produce identical values for all legacy projection fields. The
current reader also exposes Emissions. The older binary rejects the
opt-in profile fixtures that the current binary accepts.

The [live peer swap](../evidence/krabb-peer-migration-live.json) moved a legacy
snapshot from the published peer into the current build under local pause.
It then resumed, appended a signed decision, rolled back to the published
peer and appended a third decision. Switching forward again recovered all
three. The older peer rejected the separate segmented snapshot, whose bytes
remained unchanged. The check used the current operator client for both
peer binaries. The Krabb host runtime version was unchanged.

## Restricted native socket

A peer and its trusted Krabb adapter can run as different Unix users. Give
the peer a private working directory and an adapter directory that the peer
owns with mode `0710` and an explicitly provisioned group shared with its
trusted adapter. Set `BICAMERAL_NATIVE_SOCKET` to an absolute socket path in
that adapter directory for the peer and plugin launcher. Set
`BICAMERAL_NATIVE_MESH` in the launcher. A launcher configured without the
shared socket uses the established same-user local transport. Use a separate
peer and adapter group for each trust boundary.

The group socket accepts only scoped native operations, including observe,
judge, listen, verify, decide and signal. The peer still validates the grant,
session, turn, event head and deadline. Grants, raw ledger operations, and
evaluator actions remain on the peer owner's private operator socket. Keep
untrusted filesystem or shell tools outside the trusted adapter group. The
group grants access to the adapter endpoint, so it must contain only trusted
members. A group member can submit a host envelope, so the Krabb launcher
must retain sole group access among actor processes.

The [Linux boundary test](../evidence/krabb-native-uid-boundary.json) ran the
peer, adapter and an unrelated identity as three UIDs. The adapter signed
through its provisioned grant, and Node independently verified the event.
The adapter could neither read the operator key nor invoke an operator
operation through the group socket. The untrusted identity could not use
the group socket. The test drives the real plugin RPC directly with a
controlled Krabb host envelope. See [native decisions](native-decision.md)
for inference and runtime provisioning measured through Krabb itself.

| Compatibility surface | Live evidence |
|---|---|
| Previous to current peer, original wire | Opened existing state and appended a signed event with the current peer. |
| Current to previous peer, original wire | Opened the updated state and appended a third signed event after rollback. |
| Experimental segmented store at the previous peer | Rejected the format and preserved the snapshot bytes. |
| Krabb host tools | Krabb 0.1.1 installed and dispatched the plugin. Krabb 0.1.0 rejected installation because the manifest requires 0.1.1. |

The [host release check](../evidence/krabb-host-release-interop.json) uses the
upstream release binaries and disposable homes. Its 0.1.1 smoke uses a
scripted loopback provider to exercise the actual host's plugin tool
registration and dispatch. The live inference campaign provides the
separate evidence for a real model on the supported host.
[Krabb stable releases](https://github.com/krabblab/krabb/releases)
