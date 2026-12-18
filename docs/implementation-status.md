# Implementation status

Work in progress on the local native Krabb branch. This ledger distinguishes a
working component from a completed acceptance criterion. The [active roadmap](implementation-roadmap.md#active-roadmap--18-december-2026) and [prospective study](benchmark-plan.md#prospective-study) describe planned work. R0–R6 and F+ carry no new completion claims.

| Milestone | Implemented and exercised | Acceptance work still open |
|---|---|---|
| 15A | Host timing, reused turn identifiers, unchanged default pulse, optional slower manifest, paired cold/warm timing sample and native caller-timeout probe. | A controlled stall continued after the caller exited. Two real provider streams completed 2.191 and 8.194 seconds after timed-out slots. Provider-side cancellation remains a runtime limitation. |
| 15B | Scoped native reads, writes and signals, signed fixtures, peer restart and idempotent retry, conflicting and expired requests. | A restricted group socket was verified under distinct Linux UIDs. Keep Krabb's trusted adapter and untrusted model tools in separate security principals. |
| 15C | Pre-voice judgment, explicit signed dissent in a live turn, controlled reflection and recovery vectors. | Frequencies of spontaneous reflection and recovery across repeated model runs. |
| 15D | Independently scheduled processes, separate peers and Krabb daemons, TLS replication, 38 verified decisions in 40 slots, a native outage/restart run and a separate Docker transport fault test. | The 38/40 coverage gate passed. An early signed record was held until the actor's shifted opening over real TLS. Extended partition, physical clock-disagreement and cancellation matrices remain. |
| v0.16 | A live model stages a bounded verification task. A later model decision carries the signed result. A local scheduler can read an append-only sensor journal. The executor reused the same signed ticket across peer pause, failed publication and restart. | Long-running sensor recovery and work generation beyond the local recheck. |
| v0.17 | Signed sensor outcomes, duplicate rejection, independent per-origin reliability, and replicated-outcome fixtures. | Replicated controlled outcome verified over mutual TLS. An archived live model outcome was independently verified and replayed over mutual TLS. Fresh model inference on separate hosts and held-out evidence remain open. |
| v0.18 | Opt-in segment storage beyond 4096 records, cached verified reads, measured reopen at 8192 signed events, recency and origin projections and a 65-prerequisite TLS catch-up. | Offline checkpoint verification now binds actor heads, replay and native grant records. Repeated reversals and a stationary control were exercised with full coverage. The reversal run sustained no recoveries. Bounded replay after compaction and deployment-level resource measurements remain open. |
| v0.19 | Condition runners, paired private streams, a three-seed exploratory study and a completed four-seed counterbalanced replication under equal provider caps. Native patch selection was graded independently. | Estimate efficacy at matched realized compute and independently reproduce the study. An approved-only grant restored software coverage to 8/8. Retained and reset each produced 3/4 accepted repairs on two issues. Transfer across an ongoing signed journal and broader task families remain open. |
| v1.0 | Interoperability candidate, independent profile fixtures, baseline reader compatibility and dual-signed single-key rotation across epochs. | Legacy live upgrade and rollback passed with compatibility isolation for the segmented store. Broader Krabb-version coverage, offline membership quorum proofs passed against real old and successor journals. Fork handling for competing proofs and stable protocol review remain open. Official inclusion would require a decision from Krabb maintainers. |

Live artifacts are indexed in [native decisions](native-decision.md) and
[verification and retention](verification-and-retention.md). Use the
[benchmark protocol](benchmark-plan.md) to interpret comparative records.

The [Krabb maintainer brief](krabb-maintainer-brief.md) summarizes current
capabilities, comparative results and integration criteria.

An earlier [Alpine transport rerun](../evidence/docker-current-attempt.json)
stopped at the image-build timeout. The Colima guest's own Docker socket also
timed out and the guest reported 13 MiB of available memory. The current peer
cross-built as a statically linked Linux arm64 binary. Earlier Alpine evidence
remains included in the live test record.

The subsequent [Alpine transport regression](../evidence/krabb-alpine-transport-regression.json)
ran on the recovered Colima daemon. Both peers signed during the partition,
reconciled after reconnect, rejected an uncredentialed client, and retained
state through a container restart. The run's containers and network were
removed by the harness.

An independent Astra review in the same workspace recomputed the paired
scores, matched raw-sensor reference, usage and signed actor decisions. It
also verified the corrected repair decisions and reran their acceptance
checks. Independent deployment and experimental replication on another host
remain open.
