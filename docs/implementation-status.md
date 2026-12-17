# Implementation status

Work in progress on the local native Krabb branch. This ledger distinguishes a
working component from a completed acceptance criterion.

| Milestone | Implemented and exercised | Acceptance work still open |
|---|---|---|
| 15A | Host timing, reused turn identifiers, unchanged default pulse, optional slower manifest, paired cold/warm timing sample and native caller-timeout probe. | Quantify cancellation latency under actual inference load. The controlled stall continued after the caller exited. |
| 15B | Scoped native reads, writes and signals, signed fixtures, peer restart and idempotent retry, conflicting and expired requests. | Deployment with a separate OS boundary for operator resources where agent tools can access the host. |
| 15C | Pre-voice judgment, explicit signed dissent in a live turn, controlled reflection and recovery vectors. | Frequencies of spontaneous reflection and recovery across repeated model runs. |
| 15D | Independently scheduled processes, separate peers and Krabb daemons, TLS replication, 38 verified decisions in 40 slots, a native outage/restart run and a separate Docker transport fault test. | The 38/40 coverage gate passed. Extended partition, clock-offset and cancellation matrices remain. |
| v0.16 | A live model stages a bounded verification task. A later model decision carries the signed result. A local scheduler can read an append-only sensor journal. | Long-running sensor and executor recovery under real failures, and work generation beyond the local recheck. |
| v0.17 | Signed sensor outcomes, duplicate rejection, local calibration and independently generated replicated-outcome fixtures. | Replicated controlled outcome verified over mutual TLS. Live model outcome across peers and held-out evidence remain open. |
| v0.18 | Opt-in segment storage beyond 4096 records, cached verified reads, measured reopen at 8192 signed events, recency and origin projections and a 65-prerequisite TLS catch-up. | Bounded current-state checkpoints, production peak memory and write measurements, and repeated reversals. |
| v0.19 | Condition runners, paired private streams, a fixed three-seed recovery study, provider token metering and independently checked native patch selection. | Complete a larger counterbalanced recovery replication with a matched resource budget, then test retained versus reset state on new software issues. Independent reproduction remains open. |
| v1.0 | Interoperability candidate, independent profile fixtures, baseline reader compatibility and dual-signed single-key rotation across epochs. | Cross-version migration and rollback matrix, membership transition governance and stable protocol review. Official inclusion would require a decision from Krabb maintainers. |

Live artifacts are indexed in [native decisions](native-decision.md) and
[verification and retention](verification-and-retention.md). Use the
[benchmark protocol](benchmark-plan.md) to interpret comparative records.

The [Krabb maintainer brief](krabb-maintainer-brief.md) summarizes current
capabilities, comparative results and integration criteria.

The latest [Alpine transport rerun](../evidence/docker-current-attempt.json)
stopped at the image-build timeout. The Colima guest's own Docker socket also
timed out and the guest reported 13 MiB of available memory. The current peer
cross-built as a statically linked Linux arm64 binary. Earlier Alpine evidence
remains included in the live test record.
