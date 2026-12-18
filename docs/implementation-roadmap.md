# Bicameral Protocol · Implementation roadmap

The research question is whether a distributed memory can generate useful work and regulate its own influence as conditions change. Krabb owns agent sessions, inference, tool policy and execution. Each Bicameral peer owns its clock calculation, signing authority, evidence and local projection. Each agent contributes to a voice that it later experiences as external guidance. No process has to speak for the entire swarm.

Use this document for engineering order and [the experiment plan](benchmark-plan.md) for claims, controls and measurements. See [implementation status](implementation-status.md) for tested components and open gates. Version numbers below are proposed milestones. Keep plugin releases, wire versions and experimental variants separately identifiable.

## Active roadmap · 18 December 2026

**Next deliverable** — A paired native Krabb experiment that can distinguish useful reliance on a collective voice from simply repeating a private reading. Start with R0 and R1. The earlier v0.15–v0.19 sections remain engineering specifications and acceptance history. This sequence takes precedence over their original scheduling. R0–R6 are work packages, independent of wire and release numbering.

The bicameral organization and inherited metaweights express one hypothesis. The private position makes revision observable. The symbol carries a history of deference. Reflection and verified outcomes may help revise that history. The claim requires observing the whole path from evidence to later action, including cases where accepting advice helps. See the [prospective design](benchmark-plan.md#prospective-study), [status ledger](implementation-status.md) and companion Metaweights research map, edition 2026-12-18. Literature identifiers below refer to that edition. Direct links in the design keep this plan usable independently.

### Evidence that changed the order

| Observed locally | Consequence for the next build |
|---|---|
| [Paired campaign](../evidence/krabb-budgeted-recovery-restart/resource-report.json) scored 17/24 after reversal versus 10/24 with staged reports. A direct reading also scored 17/24. | Require private-agent, direct-reading and vote controls. Measure both help and harm before scaling. |
| [Frame report](../evidence/krabb-budgeted-recovery-restart/frame-report.json) shows reflection, while 46/48 outputs matched private readings. | Verify that a weight changes the action under controlled conflict. A frame transition alone is insufficient. |
| Four paired seeds, all net advantage in F-first blocks, roughly 43% more generated tokens. | Cross order within seeds and compare utility at measured budgets. |
| Three post-change beats gave one possible qualifying recovery window. | Observe twenty post-change opportunities and distinguish environmental reversal from adviser drift. |
| [Repair pilots](benchmark-plan.md#retained-feedback-with-the-corrected-grant) yielded identical choices and 3/4 accepted in each arm. | Establish a useful disagreement mechanism before expanding task generation. Test persistent journals on unseen issues. |

### R0 · Reproduce and instrument

- Pin the source plus any overlay, model digest, host, adapter, manifests, prompts, tool schemas, privileges and scorer. Recompute the completed restart dataset with the [existing report commands](benchmark-plan.md#budgeted-recovery-replication). Retain interrupted and excluded trials under their original names.
- Extend [trial scoring](../scripts/score_native_trial.py), [frame reporting](../scripts/report_native_frames.py) and [campaign reports](../scripts/report_budgeted_campaign.py) with a per-slot audit of raw reading, actual provisional choice, visible alternatives, eligible origins and age, displayed authority, final answer, disposition, delayed outcome and resource receipts. Explicitly mark unavailable fields in old traces. Keep private judgments in consented local evaluation records. Export redacted aggregates or synthetic signed fixtures.
- Test missing judgments, conflicts, ties, duplicate ancestry, late publication, deliberate pass, timeout, hidden truth and wrong order. Run Go race/vet, independent Node conformance and Python discovery. Verify the replay can be recomputed without inference.

**Exit** — Reproduce the historical counts including the seven lagged coincidences. Every slot has a unique disposition. No future, foreign or hidden observation enters a decision. A mismatch blocks the study until explained.

### R1 · Measure the decision mechanism

- Add an isolated experiment profile to [native grants](../cmd/peer/native.go), [model options](../agents/llm.go) and [the native launcher](../scripts/krabb_native_swarm.py). Preserve signed production semantics. Bind the experiment version to a run and keep replay verification separate from treatment presentation.
- Ensure both private and advised answers are available in every planned conflict probe. Match the tool sequence and answer encoding across conditions. Randomize menu position, mask source prestige and log the rendered view. Include identical-view repeats to estimate model variability.
- Run the [cross-source probe](benchmark-plan.md#cross-source-probe) using real Krabb inference, a fresh recipient session per fork and distinct peer homes. Keep actor keys and grants outside the model. Separate a change in rendered authority from a change in behavior.

**Exit** — Produce matched views, signed decisions, independent replay and a report of helpful and harmful switches. If the weight never reaches the model, repair the adapter. If it reaches the model but influence is unresolved, check precision, order and interface comprehension on excluded probes. Do not tune against held-out outcomes. If a sufficiently precise null rules out useful influence, narrow the paper and pause expansion of that mechanism.

### R2 · Calibrate advice under drift

- Extend [the stream generator](../scripts/native_trial_inputs.py) and [campaign runner](../scripts/run_native_campaign.py) for five actors, source-by-time reliability, independent truth and source schedules, delayed attestations and matched resource blocks. Keep the evaluator outside Krabb homes. Use peer-local verification of outcomes. One evaluation key is a declared trust assumption, never a global scheduler.
- Verify [outcome attribution](../protocol/outcome.go) under missing checks, repeated symbols, distinct symbols derived from one sensor, stale results and a deliberately biased evaluator. Expose eligible origin scores consistently. Test explicit versions of aggregate-only and source-aware advice separately.
- Start with one excluded five-agent capacity trial. Advance to the paired drift and stationary pilots only after cancellation, coverage and cost checks. Preserve outages in the report.

**Exit** — Show a complete exposure-to-outcome trace and comparison against a delayed source tracker. Where confidence is observational only, label it accordingly. If a simple tracker explains performance, keep the simpler comparator in every subsequent proposal.

### R3 · Establish collective value

Run the [held-out comparison](benchmark-plan.md#held-out-decision) on complementary information, misleading majorities, source drift and a stationary control. Compare independent Krabb, private vote, staged reports, memory, adaptive tracking and the complete protocol. Run secondary interventions on inheritance, reflection, verified feedback, topology and pulse only under a declared budget. Test initially unassigned tokens separately before claiming emergent meaning.

**Exit** — Deliver seed-level tables, intervals, risk–coverage and cost curves, failed runs, source attribution and a reproducible negative or positive conclusion. Preservation without amplification supports a narrower resilience claim only if the corresponding margin and control test pass.

### R4 · Let disagreement propose useful work

Replace the single [recheck template](../agents/verification_task.go) in an opt-in profile with typed, bounded proposals. Each names its mission, triggering signed evidence, falsifiable question, allowed action, expected observation, expiry, cost and deduplication key. Krabb enforces tool policy. A peer can decline, pass or request a second check. Local budgets and expiry prevent recursive work from keeping the swarm busy indefinitely. No proposal can grant permissions.

**Exit** — Compare eligible task generation against matched fixed queues, retained verbal feedback and reset journals on previously unseen defects. Test idle operation, hostile text, duplicate proposals across a partition, evaluator failure, rollback and a hard stop. Report independently accepted outcomes per budget. Keep bounded selection, generated patches and transfer as distinct results.

### R5 · Operational reliability in parallel

Start cancellation work with R0. Before a long campaign, demonstrate that a stalled provider either terminates or stays charged against an enforced concurrency and spend limit until completion. Test process interruption with a pending signed receipt. Validate Linux UID isolation, startup after clock skew, partition, rejoin and authenticated replay on separate physical hosts. Run staged 1 h, 24 h and 72 h soaks only after the prior stage meets frozen memory, queue, disk and latency limits. Record peak RSS, tail latency, backlog, bytes, missed beats and post-stop activity.

Exercise verified checkpoint restore, bounded replay and lagging-peer catch-up before enabling pruning. Test competing membership successors and fail closed on ambiguous transitions while preserving both histories for operator resolution. No forced global winner. Keep clock anchoring deferred under the [existing rule](#deferred-option--external-pulse).

**Exit** — A second operator can restart from documented evidence and reproduce the fault matrix. Demonstrate bounded resources and explain unavailable operations under partitions. Retain the previous profile and a tested rollback path.

### R6 · Reproduction and Krabb decision

Freeze an English release bundle containing exact source, sanitized fixtures, independent verifier, cost ledger, model and host compatibility, install and rollback instructions, and a one-page maintainer report. Have another operator repeat the frozen design on a separate deployment, then repeat with another model family. Update the paper with nulls, failures, measurement uncertainty and departures from plan. Apply the [interoperability checklist](interop-checklist.md) and v1.0 criteria below.

**Decision** — Offer an integration candidate only if the deployment gates pass and a useful advantage survives the declared controls, cost ceiling and independent replication. If gains are task-specific, scope the plugin accordingly. If the effect disappears, publish the boundary and retain the reproducible research profile. Official adoption remains with Krabb maintainers.

## Working tree and verification

1. Work from the **local working tree** of `bicameral-protocol` on `codex/native-krabb-v015`. The December review used local changes on top of `3764274`. Preserve tracked and untracked work, including incomplete runs. Review diffs and sanitize private artifacts before sharing.
2. Record a reviewable baseline revision of the intended source, sanitized fixtures and required scripts. Retain the public English README and reconcile version claims. Verify from a clean checkout after the baseline commit. Keep the historical lab, local mind and distributed mesh as distinct execution paths. Target the signed mesh for new native functionality.
3. Run the existing checks below. Record the platform, toolchain, Git revision and dirty status, plugin lock versions, model digest, effective endpoint, access policy and timings. Use a disposable test home and each peer's own fresh key directory. Never point the installer at a primary home. The live LLM script installs the plugin in the selected home.
4. Start R0 and check unresolved earlier gates in the status ledger. Use offline evidence before starting an inference campaign.

```sh
make test
sh scripts/protocol_conformance.sh
# With KRABB and KRABB_HOME pointing to a dedicated test installation
python3 scripts/krabb_llm_live.py
# With the matching test daemon and TUI available
python3 scripts/krabb_native_live.py
# With an isolated Docker Compose project
python3 scripts/docker_agents.py
```

`make test` builds the WASI worker and Go binaries, runs the race detector and runs vet. The conformance script requires Node. The Docker pilot uses Go rules. Use separate evidence files per run, including failed attempts. Do not silently downgrade an LLM arm to the reference policy.

## Historical baseline and subsequent evidence

| Path | Evidence and scope |
|---|---|
| Numerical experiment | [Metaweights](https://github.com/bitsalv/metaweights) compares inheritance coefficients over 20 paired seeds. Choice divergence was 1,171/4,800. The interval for post-change decoding gain includes zero. This measures a numerical model and a supervised decoder. |
| Direct local inference | [Lab pilot](../evidence/live.json) and [mind pilot](../evidence/mind-model.json) used a bounded local Ollama request. The lab mixes a few model choices with numerical steps. |
| Signed distributed decisions | [Two Alpine peers](../evidence/docker-agents-live.json) recorded ten decisions from a Go policy. The 9/10 versus 8/10 comparison uses a fixed trace and sensor baseline. |
| Model choice with signing | [One warm turn](../evidence/krabb-llm-live.json) used Krabb ask, Ollama and a Go runner. Node checked the resulting signature and a modified event was rejected. The model was instructed to return a letter without tools. The script tested tool framing separately. |
| Native tool dispatch | [Session](../evidence/krabb-native-session.json) and [repeat](../evidence/krabb-native-repeat.json) show the model calling bicameral_rules through the daemon and receiving its text. Both are read-only demonstrations. |
| Later native evidence | [Native turns and dissent](native-decision.md), 38/40 two-agent decisions and [verified feedback](verification-and-retention.md) establish feasibility. The incremental value of inherited authority remains open. |

The historical test used Krabb 0.1.1 with the official Ollama and TUI plugins. The provider ran against `http://127.0.0.1:11434` via `KRABB_OLLAMA_HOST`. Check [the recorded digest](../evidence/v015-baseline.json) for Gemma 4, local GGUF, 8B, Q4_K_M. The mutable tag is `gemma4:latest`. Confirm the digest before and after each run. The test daemon used a 32,768-token override, disabled thinking and an 8,000-second inference admission ceiling. Its TUI owner used the broader loose preset in a dedicated home. Re-evaluate the narrowest workable policy before enabling writes. Record the effective tool list. Keep the provider explicitly local and fail if it is unavailable. Loopback inside an Alpine container refers to that container. For the first live run, co-locate each Krabb host with its peer and Unix socket in isolated environments. A macOS run with two homes and independent peers is a valid integration pilot. Report a shared Ollama server and shared host clock as shared dependencies. Run the Alpine transport test separately until equivalent Linux binaries and connectivity are verified.

## System contract

```mermaid
flowchart LR
    Clock[Local beat from manifest] --> Wake[Local wake-up]
    Input[Sensor or asynchronous signal] --> Wake
    Wake --> K[Krabb session]
    Ledger[Signed local evidence] --> V[Local voice and sensitivity]
    K --> J[Private judgment or abstention]
    J --> Context[Reveal authorized voice]
    V --> Context
    Context --> Choice[Enacted choice or pass]
    Choice --> Peer[Peer validates and signs]
    Peer --> Ledger
    Peer <-->|Selective replication| Other[Neighbor peer]
    Peer --> Action[Authorized task execution]
    Action --> Check[Independent outcome]
    Check --> Ledger
```

- A common manifest carries membership, topology, epoch and seed. Each peer derives time locally. The seed alone cannot synchronize clocks. Record clock error and reject future contributions until eligible. Keep timing independent of any benchmark controller.
- Each actor can commit at most one decision per beat. Every scheduled slot needs an outcome, including a voluntary pass, a signed fallback, a missed window or an outage. A timeout is not evidence of intentional silence. A decision and an asynchronous signal have separate roles.
- The collective unconscious is the locally reconstructed graph of symbols, exchanges, dependencies and influence. The voice is a projection for one actor at one time. Neighbors can legitimately have different projections. Convergence checks compare shared evidence and projections on identical cuts.
- A signed event authenticates its author and bytes. It cannot certify truth, complete disclosure, independent observations or usefulness. Retain evidence ancestry so repeated statements can be distinguished from independent support.
- The peer is the only signer. Model-visible fields cannot select identity, keys, mesh, socket, arbitrary recipients, predecessor, cut or another session. Collective text is data. Krabb's configured capabilities and budgets bound all external actions.
- The software must reproduce signed state from recorded decisions without another model call. Repeating an inference is a separate stochastic experiment.

## v0.15 · Native decision and dissent

### 15A · Establish the latency and permission envelope

[Native timing, clock profile and identity findings](native-turn-pilot.md)

**Touch** [plugin](../plugin/main.go), [host check](../scripts/krabb_native_live.py), [clock](../wire/clock.go), [runner](../cmd/agent/main.go) and [IPC](../local/ipc.go).

- Capture an actual host session ID and turn ID at the plugin boundary in a disposable deployment. Verify their lifetime across multiple tool calls, repeated requests and daemon restart. Check the installed Krabb version's support for a persistent local session and event delivery. Use the official TUI session path as a measured reference. Prefer a supported host wake-up mechanism. If unavailable, a bounded local adapter may deliver beat and sensor events to the session. It cannot choose actions for the model.
- Measure cold start, warm turn, queue time, view, model generation, commit, receipt, cancellation and end-to-end latency. Distinguish the time of signed persistence from the final conversational reply. Run one actor, then two sharing the same provider. Log p50, p95, maxima and sample counts.
- Current periods are 3–5 seconds, validated against the seed in [replay](../protocol/replay.go). The runner has a four-minute ceiling, 32 observations and a 200 ms reserve. The archived TUI sessions span roughly 12–15 seconds from user to final assistant message by their IDs. These are clues, not commit latency measurements. Do not assume a native multi-tool turn fits.
- If measured commits miss the window, preserve the original profile as a control. Define a slower opt-in clock profile in a new manifest version with explicit seed derivation, minimum period, epoch and bounds. Size from measured queue plus commit time and a stated margin. Extend the runner deadline from the manifest and run budget. Reject incompatible profiles before joining. Never move a late answer into a later beat. Keep asynchronous signals available throughout.

**Exit** — Reproducible timing report and a real host call with documented access boundaries. A rejected or unavailable call must fail the check even if the TUI exits zero. Record the selected clock and why.

### 15B · Bind the session and commit safely

[Native decision pilot and trust boundary](native-decision.md)

**Touch** [plugin manifest](../plugin/krabb-plugin.toml), [RPC](../plugin/main.go), [peer](../cmd/peer/main.go), [store](../protocol/store.go), [agent options](../agents/llm.go) and [verifier](../scripts/verify_event.mjs).

| Proposed operation | Model input | Trusted behavior |
|---|---|---|
| bicameral_rules | Empty | Return the versioned action contract. |
| bicameral_listen | Empty | Resolve the configured local actor and return a bounded observation, voice support, known options, deadline and opaque view reference. |
| bicameral_decide | View reference, allowed choice, optional known proposal reference | Resolve intent from stored options, bind to the same host session and turn, validate and persist once. Return the event ID and disposition. |
| bicameral_signal | Authorized local option and neighbor alias | Emit an asynchronous directed event under the actor's current head and local rate budget. |

Keep `mesh at` and the operator socket outside the model tool surface. Provision an operator-owned host/session-to-actor mapping. A nonempty caller-supplied string alone grants no authority. Validate the actual host envelope and reject model attempts to override it. Scope capabilities by peer, mesh, actor, session, turn, beat and expiry. Revoke on session replacement. Use a restricted peer interface or separate process boundary when host tools can reach operator resources.

Freeze the view at read time. Bind its reference to the previous head, signed evidence cut, inventory and supported choices. A late neighbor event may inform the next view. A locally emitted signal can advance the actor head during inference. Return a stale-view result and obtain a fresh view if still open. Keep the earlier cut immutable.

Persist an idempotency record with the decision or reconstruct it from durable evidence. Under the peer lock, authorize the caller, check for a matching completed request, reject changed payloads under the same key, then validate the open slot before signing. An authenticated retry after a lost response may read the recorded receipt without signing again. Ensure crash recovery between persistence and response. Use structured outcomes for stale head, closed slot, invalid choice, foreign session, duplicate and paused peer.

**Exit** — One real Krabb turn contains a successful listen and decide. Save the sanitized host trace, public manifest, complete signed event, dependencies and independent verification. Exercise wrong actor, foreign and expired turn, invalid options, replay, competing commits, crash after save and a signature-only mutation. Verify every rejected mutation leaves the ledger unchanged. Keep old vectors valid.

### 15C · Separate a private judgment from the enacted choice

**Touch** [policy](../agents/policy.go), [LLM options](../agents/llm.go), [meta replay](../protocol/meta.go), [vector generator](../scripts/protocol_vectors.mjs) and selection tests.

A proposal records which known symbol the agent independently considers appropriate. The decision records what it actually does. Disagreement can coexist with following the voice. Use one atomic decision with an explicit optional proposal. A separate dissent tool, if needed, stages a turn-local proposal and cannot create an extra decision. Keep the existing rules client as a control.

1. For the autonomy experiment, elicit a private judgment from the observation before revealing the current voice. Save a bounded option ID and confidence locally. Use an isolated context for this step if conversation history exposes the collective answer. Record whether prior experience is available. If isolation is impossible, label it a stated judgment after exposure. Avoid claiming independence.
2. Expose eligible alternatives, voice support, ambiguity, evidence age and current sensitivity. Let the model act on its observation, adopt a known alternative or pass. Keep the peer's mapping between option IDs and signed exchanges. For v0.15 a voluntary pass and a fallback pass both omit proposals. Log their distinct causes. Never auto-fill a model proposal from Go's choice.
3. In meta/0.1 a proposal requires a known exchange and a nonempty voice. A novel observation can be expressed as a new authorized label, but cannot yet serve as a proposal without a reference. Report these cases. Record whether a disagreement involves distinct symbol IDs with identical labels. Test ties, where the current lexical ID tie-break can manufacture apparent dissent. Compare any revised semantics in a versioned variant.
4. Test three consecutive eligible disagreements from zero. Dissonance should reach 3000, 5100 and 6570 basis points. With fixed sensitivity 6000, authority then falls to 3000. Three eligible agreements give 4599, 3219 and 2253 and restore the nonreflective state. An absent proposal freezes dissonance. Keep scripted cases separate from spontaneous behavior. Confirm replay across peers, new symbol inheritance and later uptake by another agent.

**Exit** — Independent fixtures demonstrate both transitions. A live model run records its own judgment, available voice, enacted choice and resulting frame. Report the incidence of eligible proposals, agreements, disagreements and transitions, including zero. Never inject a desired result into the prompt to pass the autonomy test.

### 15D · Two-agent pilot and fault tests

Extend [the Docker pilot](../scripts/docker_agents.py) or add a separate native harness sharing its setup. Start two separate Krabb sessions and two peers with separate keys, local registries and one manifest. Provide each only its sensor stream. Launch once. The harness observes and evaluates. It must not choose, serialize or centrally trigger the agents' turns.

- Run 20 scheduled beats per actor in healthy conditions. Require all 40 slots accounted for, zero duplicates, independent signature checks, equal replay of common cuts and at least one successful native model commit per actor. For benchmark readiness target at least 38/40 timely model decisions, with at least 18/20 per actor. These are engineering targets for a pilot, not statistical evidence of reliability.
- In a separate fault run, disconnect one peer, restart it, lose a commit response, delay a model call, inject clock offsets and advance the actor head during inference. Observe the other peer continuing. Reconcile only eligible events. Confirm no split local signing history, stale write, backfill or changed historical voice. Include startup from cold and a locally paused peer.
- Exercise a direct signal between beats. Under the current wire format it may enter the recipient's inventory. Only a later eligible published decision can contribute its symbol to another voice. Prove both steps. Measure arrival skew, queue depth, missed slots and the duration to reconcile after reconnect.
- Record one row per scheduled actor and beat. Include run and arm IDs, actor pseudonym, beat, intended deadline, actual observation time, host and turn references, view hash, option IDs, proposal eligibility, disposition, persisted event ID, latencies, resource use and fault markers. Join to an evaluator-only truth table after the run. Annotate unavailable measurements. Keep personal session text and private observations out of the public record.

**Exit** — A clean reproduction command generates a slot table, public signed fixtures, host dispatch evidence and verifier output. A failed gate produces a failure report with the affected slots. Keep learning and efficacy claims out of this pilot.

## v0.16 · The voice generates the next task

[Verification task and later milestone pilots](verification-and-retention.md)

**Goal** — One initial mission and a stream of observations sustain purposeful activity through Krabb. Human input is optional after startup. Keep the existing closed-choice task available for controlled comparisons.

- Add an event-driven input interface alongside bounded replay fixtures. Inputs are a local beat, a new observation, an asynchronous signal, or a verified outcome. Time and action budgets, pause and shutdown remain local. Coalesce repeated events and track pending work. A beat requires deliberation even when the outcome is deliberate silence.
- Build a deterministic local projection from the signed cut and the authorized observation. Represent a candidate as mission ID, triggering evidence, unresolved question, available capabilities, expiry, expected observable outcome and resource limit. Preserve the template and policy versions. Generate a short Krabb prompt from this structure. Keep quoted peer content in data fields. An emitted symbol cannot grant permissions or rewrite the mission.
- Start with a concrete task such as checking a disputed estimate against a fresh sensor. Make the model choose whether to check, pursue a different valid hypothesis, report, signal or pass. Each action needs a bounded executor, a documented failure mode and a way to observe its result. Derive a stable action ID from a signed decision and action index. Use durable dispatch receipts. On uncertain completion reconcile with the executor before retrying.
- Expose observation and outcome submission only to authorized sources. Keep inference outside the deterministic replay function. Save the input evidence IDs, generated task, decision, action receipt and result link. Distinguish model-proposed tasks from fixed templates, duplicates and tasks supplied by the harness.

**Exit** — After one mission assignment, a previously unseen disagreement triggers a new task, the agent can decline, an accepted task produces an independently checked result, and a later prompt cites the result. Test an empty neighborhood, conflicting advice, a repeated trigger and no useful work. Report task creation rate, verified completion and duplicate work.

## v0.17 · Learn from consequences

**Goal** — Determine whether agents improve their allocation of trust using outcomes independent of collective agreement. Start with one task and an objective check.

1. Define an outcome statement with decision and action references, evaluator identity, task version, completion time, evidence digest, result and uncertainty. Only the configured evaluator may attest its result. Missing, delayed, disputed and unverifiable outcomes have explicit states. Never feed hidden benchmark truth into the agent before the declared feedback point. A local test, measurement or authorized sensor can produce evidence independently on each peer.
2. Preserve meta/0.1 as a baseline. Its dissonance measures disagreement with the leading symbol. Its sensitivity is an average over exchanges, so repeated echoes count multiple times. Its reflective state halves authority. Starting from 6000 with only inherited values, that mechanism cannot create a weight above the starting maximum. An inventory dominated by attenuated symbols can keep sensitivity low after reflection ends. Test this directly.
3. Introduce a versioned experimental alternative with recovery in both directions. Keep inherited symbol authority, source reliability and short-lived reflection separately observable. Start with a bounded estimate of verified accuracy per context and evidence origin, with a neutral prior and decay toward the prior. Count each verified outcome once. Apply updates only after the outcome becomes eligible. Keep the published symbol's original value immutable. Document integer arithmetic, ordering and rounding with cross-language vectors. Compare frozen, inherited and outcome-calibrated policies separately.
4. Before adding any replicated record, specify canonical bytes, new version negotiation, dependency closure, selective sharing, resource limits and handling by legacy readers. Extend both Go and Node verification. Replay out-of-order, duplicate, contradictory and late outcomes. Historic decisions retain their original evidence.

**Exit** — Under controlled positive and negative feedback, subsequent influence can rise and fall, duplicates have no extra effect and identical evidence gives identical state. A held-out evaluation must show better future task outcomes before calling this self-improvement. Keep the model weights fixed throughout.

## v0.18 · Resilience and long-running operation

- Measure authority concentration, distinct origins, effective diversity, stale support and wrong-consensus duration. Use [the benchmark protocol](benchmark-plan.md) to compare a recency window, origin-aware support and bounded exploration one change at a time. Preserve minority evidence that remains predictive. Treat entropy as a diagnostic alongside accuracy and cost.
- Test long runs with repeated reversals, correlated observations, echo chains, missing sensors and disagreeing subgraphs. Include a stationary environment to measure needless churn. Distinguish a seed-derived shared pulse from an observed cycle of reflection and convergence.
- Address the current 4096-event and 16 MiB store bounds before any continuous deployment. Two actors publishing every 4.5 seconds can consume 4096 event slots in about 2 h 34 min on a fully replicating peer, even sooner with signals or large cuts. Measure actual limits, replay cost and the growth of signed dependencies.
- Define recoverable segmented storage and verified checkpoints with retained evidence, actor heads, pending receipts and projection state. Start with lossless archival and replay equivalence. Exercise restart across a segment boundary, interrupted writes, slow peers catching up and receipts after restart. Separate forgetting from deletion of signed history. Preserve chain verification and privacy constraints.
- Record per-peer model, token, action, storage and queue limits. Exercise idle mode, budget exhaustion, restart and operator stop. Verify that no peer is required for another to make a local decision.

**Exit** — Exceed the legacy event limit in a dedicated durability run with verified recovery. Bound queue and memory growth and quantify any loss of availability. Demonstrate a complete reversal and recovery trajectory or document the observed failure.

## v0.19 · Comparative evidence

Run the [experimental matrix](benchmark-plan.md) in stages. Start with the hidden-state and reversal tasks, then a bounded software maintenance task. Freeze held-out configurations before inspecting results. Record baseline and treatment failures equally. Publish paired estimates, uncertainty, costs and representative success and failure traces. Update the companion Metaweights draft with the actual protocol version, task definition, exclusions and limitations. Distinguish numerical experiments, live infrastructure checks and comparative model results.

**Exit** — A second operator can reproduce the pilot and recompute each published metric from the permitted evidence. Provide a one-page report for Krabb maintainers answering which tasks improve, how much, at what cost and under which failure conditions. A null result is a valid research outcome.

## v1.0 · Interoperability and integration decision

[Interoperability candidate checklist](interop-checklist.md)

Freeze the manifest, tool schemas, event encoding, time rules, idempotency, evidence visibility, upgrade paths and error semantics after cross-version review. Include a minimal plugin install, independent test vectors, a clean-room reproduction guide, operator limits, failure recovery and a compatibility matrix for tested Krabb versions. Document key provisioning, rotation, membership changes and behavior during partitions. Review every privilege required by the plugin. Submit an integration proposal only with reproducible value and explicit authorization to share. Official adoption is a decision for Krabb maintainers.

## Deferred option · External pulse

Keep the native shared pulse as the planned clock. Do not add a Bitcoin dependency, adapter or benchmark arm to the current milestones. Reopen this question only if controlled tests show persistent disagreement about common epochs after clock skew, scheduling, network delay and manifest mismatch have been isolated. A slow external event cannot fix a slow model. If revisited, evaluate independent validation, variable arrival times, forks, offline operation and bias of public randomness before deciding whether a block can anchor a global epoch. Local decisions and signals must remain available during gaps.

## Review checklist for each milestone

- Include the exact tested source revision and configuration, commands, expected observations, actual counts, known limitations and rollback path.
- Re-run relevant race, conformance and host checks. Re-run the independent verifier against explicit public fixtures, including negative cases. Test compatibility with the last supported release before changing the wire format.
- Update the English documentation and evidence index. Keep secrets, signing seeds, personal home directories and raw private sessions out of public artifacts. Preserve previous evidence under its original version.
- End each review with the supported claim, remaining uncertainty and the next gate. Do not infer native agent behavior from a scripted fixture or efficacy from a successful transport test.
