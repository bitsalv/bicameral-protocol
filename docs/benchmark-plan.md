# Does Bicameral Protocol help Krabb agents?

**Proposed evaluation design · 16 December 2026**

[Engineering dependencies and release gates](implementation-roadmap.md)

Measure the value of the protocol for the same agents on the same tasks under matched resource ceilings. The first claim concerns the full protocol against independent Krabb agents. A second comparison against ordinary communication tests whether the benefit extends beyond exchanging messages. Estimate each mechanism separately before attributing any improvement to metaweights, pulse alignment or autonomous task generation.

## Evidence ladder

| Level | Scope | Permitted conclusion |
|---|---|---|
| Numerical reference | Simulated choices, known sensor streams, controlled interventions | A mechanism changes a trajectory under specified assumptions. |
| Integration pilot | Two Krabb sessions, two signed peers, 20 beats per actor | Tools, timing and replay work under the recorded conditions. |
| Comparative model trials | Randomized paired conditions, unseen task seeds, actual host use | Estimated task effect and resource cost in the tested environment. |
| Independent reproduction | A second environment and a second model or model family | Evidence about portability and limits of generalization. |

The historical alpha experiment changes an inheritance coefficient in a numerical model. Its decoder has access to past labels. The ten-decision Docker pilot uses Go rules on a fixed trace. Existing native sessions exercised the rules tool. None supplies the comparative model result.

## Conditions to implement

Every condition uses the same fixed mission, actor count, observations, model digest, host policy, available task actions, per-agent resource ceilings and evaluation horizon. All receive the same number of scheduled opportunities. Keep ordinary Krabb session history available under an identical retention policy. Use fresh homes or fully reset state across arms. Preserve the same feasible graph wherever there is exchange. The evaluator's private records are never available to actors.

| Arm | Inputs and intervention | Primary comparison |
|---|---|---|
| A · Independent Krabb | Each agent has its own observations, local history and task tools. A neutral local scheduler provides equal opportunities. No shared channel or Bicameral tools. | F minus A estimates total added value. |
| B · Ordinary exchange | A plus direct neighbor reports with the same observation horizon, timing and message budget. Supply the latest eligible reports in stable order. No aggregation into authority. | F minus B estimates value beyond direct communication. |
| C · Shared memory | B plus a retained neighborhood history with the same eligible evidence, context token cap and retrieval horizon as F. Expose the records without a collective recommendation. | F minus C tests what the collective projection adds. |
| D · Frozen authority | Use F's prompt, graph, signals and clock. Hold voice authority at the preregistered initial value, including during disagreement. Record shadow updates for diagnostics only. | F minus D tests adaptive authority as a whole. |
| E · Shifted phase | Use F with deterministic actor offsets and the same period, number of decisions and resource ceilings. | F minus E tests phase alignment. |
| F · Full protocol | Local symbolic voice, explicit proposals, reflection, agreed clock and the declared version of the learning rule. | Record exact plugin, manifest, meta and task versions. |

For E, use an experimental scheduling profile with a common underlying time coordinate and explicit actor window offsets. Only earlier eligible evidence may enter a view. Keep sensor streams indexed by opportunity and compare time since change as well as opportunity count. Report differences in available evidence age and count. Preserve normal replay validity or version the experimental wire format. Never relabel a synchronized run as staggered after collection.

After the primary contrasts, test inheritance separately by permuting metaweights across eligible symbol origins while preserving the marginal distribution. Test the outcome rule by disabling outcome updates while retaining inheritance and reflection. Compare generated tasks against a fixed task queue with matched resource limits. Avoid combining all variants into one uncontrolled comparison.

## Task A · Collective estimation

Start with a hidden two-state process and private noisy observations. The evaluator generates a complete stream before the run. Only the current private observation and confidence are delivered. The true answer is withheld until the declared feedback delay. Keep symbols and evaluated answers distinct by recording each actor's answer through a stable output interface. An agent may pass. Enrollment requires both true classes over the evaluation horizon.

Use the existing east/west trace only as a regression fixture. In the pilot vary independent noise, a shared misleading source and neighborhood topology. Record both individual reports and the collective estimate. Predefine the collective decoder, tie and missing-answer rules. If labels are supplied by the harness, state that the experiment measures coordination with supplied labels. Emergent symbolic meaning requires a separate task with initially unassigned tokens and held-out decoding.

**Primary score** — For each true class divide correct, timely model answers by all scheduled actor slots in that class. Average the class rates equally within each seed. Voluntary passes, fallbacks and missed slots score zero here. Also show coverage, accuracy conditional on a committed answer and performance of all executed decisions. A Go fallback must never be reported as a model choice.

## Task B · Recovery from a wrong convention

This is the priority scientific experiment. First let a stable pattern form. Reverse the relevant condition without announcing it. Repeat with an initially misleading majority, a valid minority source, temporary network partitions and a no-change control. Separate sensor reliability changes from state reversals. Fix the time of each intervention before launch. Agents must receive enough independent evidence to make recovery possible.

**Primary recovery measure** — Proposed pilot rule: count scheduled opportunities after a reversal until the first three consecutive opportunities with at least 75% of actors correct, counting missed slots in the denominator. Record elapsed time too. With two actors this requires both to be correct. Freeze the threshold and horizon before held-out runs. Report non-recovery by the horizon, restricted mean waiting time and the full recovery curve. Keep censored runs in the analysis.

**Diagnostics** — Measure the fraction of opportunities where at least 75% adopt the same wrong answer, longest such streak, time to the first correct minority report, time to propagate it, dissonance, reflective occupancy and transitions, subsequent recovery of authority and concentration by evidence origin. Plot entropy of symbol use with its sample size and vocabulary, answer diversity and accuracy. Low entropy can coexist with unanimous error. Count spontaneous transitions separately from injected proposals.

## Task C · Autonomous work and improvement

Use an isolated, resettable software fixture with known defects, visible checks, hidden acceptance tests, fixed compute and a bounded action set. No deployments or external writes. Give one persistent mission at startup. Make observations available through Krabb. Log the causal sequence from a trace to a proposed task, action, independent test result and future decision. Prevent agents from editing the evaluator or its hidden tests. Retain every attempted task and its cost.

Measure verified defects resolved per fixed budget, regressions, redundant tasks, time without useful work and human interventions. For learning, compare retained state with reset state on matched **new** problems at multiple checkpoints. Freeze the underlying model and tools. Keep test feedback timing equal across arms. Distinguish improvements caused by repeated attempts on one fixture from transfer to unseen work. Reserve the term self-improvement for reproducible gains on new work at comparable cost.

## Run order and analysis

1. **Validate controls.** Use synthetic fixtures to verify visibility, time eligibility, correct scoring of misses, phase offsets, frozen authority, disabled feedback, repeated ancestry and independence of random streams. A single agent with exchange disabled should see no neighbor evidence. The same seed must produce the same exogenous stream across arms. Derive separate task, topology, clock, order and model seeds wherever supported. Log stochastic provider behavior when seeding is unavailable.
2. **Estimate feasibility.** After the native 40-slot integration gate, run a small excluded pilot. Suggested starting point: four actors, 40 opportunities each, three paired pilot seeds, arms A/B/F, one repeat. This is 1,440 scheduled slots. Start with one seed and measure cost before expanding. Treat one slot as potentially several inference calls. Estimate time, tokens, queueing and storage from measured calls. Adjust pilot size to available capacity and keep it separate from the main study.
3. **Freeze the design.** Record primary hypothesis, practically meaningful effect, tolerable extra cost and regression margin, paired sample size based on pilot variance, repetitions, stopping rule, timeouts, missing-data policy and held-out seed commitment. Use paired power calculations or resampling on pilot data. A default numerical effect threshold would be arbitrary before costs and task value are established. Predeclare a fixed maximum budget. Mark a budget-limited study exploratory if underpowered.
4. **Run paired trials.** Randomize arm order within task seed and hardware block. Reset state, use matched warm-up and distinguish cold starts. Log CPU/GPU time where available, model calls, tokens, wall time, queueing, bytes and messages. Give each arm a matched cap. If F spends more, also compare against a baseline allowed the same realized compute. Include model repeats nested within task seeds. Preserve failures and exclusions with reasons. Rerun infrastructure failures only under the frozen rule.
5. **Estimate and report.** Average repeated trials within each seed, then compare paired seed-level outcomes. Use seed-level resampling for 95% intervals, report exact sample counts and publish per-seed deltas. Use one prespecified main contrast per task with the others explicitly secondary. Apply a prespecified multiplicity correction to any family of confirmatory claims. Avoid counting correlated beats as independent samples. Show costs, conditional quality and missed slots alongside primary scores.
6. **Decide.** An integration proposal should identify a task where the confidence interval supports a practically useful gain over independent agents, the ordinary exchange comparison supports added value, and costs and regressions meet the frozen limits. If F only beats A, report a communication benefit and investigate B. If F increases agreement while worsening recovery, report the failure and revise authority calibration. Publish null and negative findings.

## Reproduction package

Provide a versioned configuration, exact source revision, dependency and model digests, execution command, sanitized per-slot records, signed public fixtures, evaluator code, analysis command and aggregate report. Include a machine-readable table of arm settings and checks that every scheduled slot appears exactly once. Make the evaluator usable without rerunning inference. Release private data only in aggregated or sanitized form. Keep this plan and the eventual measured results clearly dated and distinct.

## Implemented offline commands

```sh
python3 scripts/native_trial_inputs.py /tmp/bicameral-trial-42 --seed 42 --beats 20
python3 scripts/krabb_native_swarm.py --beats 20 --observations /tmp/bicameral-trial-42/observations.json > /tmp/bicameral-arm-f.json
python3 scripts/score_native_trial.py /tmp/bicameral-arm-f.json /tmp/bicameral-trial-42/truth.json
```

The seeded generator writes observations and truth separately. Keep the evaluator
file outside both Krabb homes. The generated fixture has one hidden reversal and
independent per-agent noise streams. The scorer validates slot coverage, resolves
symbol ancestry and retains censored recovery runs. This command measures one
native condition. A single seed is a pilot and provides no comparative estimate.

The control runner implements A, B and C via fresh Krabb sessions on paired
observations. Its only custom tool is the generic benchmark_report scorer.
The tool has no collective state or signing authority. B exposes the previous beat's eligible
neighbor report. C retains up to 20 beats of those reports. The native
runner supports D with constant voice authority and shadow replay, E with
manifest-derived offsets and F with inherited authority and reflection.
A shifted actor receives a full local window. Only earlier **numbered** beats
can enter its voice, even when a same-numbered neighbor event arrived earlier
in wall time. Compare elapsed time and evidence age separately. The current F
command exercises the signed swarm without the optional outcome-feedback
mission. A calibrated F condition needs a distinct arm version.

```sh
python3 scripts/krabb_direct_baselines.py --arm A --observations /tmp/bicameral-trial-42/observations.json > /tmp/bicameral-arm-a.json
python3 scripts/compare_native_trials.py /tmp/bicameral-trial-design.json --treatment F --control A
```

The design file is a JSON array with one record per arm, seed and repeat.
Each record has `arm`, `seed`, `repeat`, `truth` and `trial`. The two
file paths are relative to the design file. The comparison rejects missing
pairs and mismatched truth, averages repeats within seed, and resamples over
seeds. It gives no interval for a single seed. Resource comparisons and
recovery curves still require the main study's preregistered report.

For a small excluded feasibility run, use
`python3 scripts/run_paired_pilot.py DIRECTORY --seed 42 --beats 2 --arms ABF`.
It runs the arms sequentially to avoid provider contention, uses a seeded order,
checks the local model digest before and after each arm, and keeps the raw trial
outputs. Input and runners support configurable actor counts with a ring graph.
A full confirmatory test still needs a frozen resource budget, reproducible
dependency capture, a sample size and a separate treatment for verified outcomes.

## Excluded pilot notes

The archived [format smoke run](../evidence/krabb-pilot-format-smoke/pilot-design.json)
used one seed and two beats per actor in each of six arms. The tool-based arms
produced eleven published decisions across twelve slots. The three direct
controls produced two across twelve slots. The control client classified the
remaining responses as invalid because they did not match its exact output
format. These figures diagnose an output interface problem. They cannot be used
to estimate what the protocol adds. A second excluded format attempt still received empty or unparsed text under a
stricter schema prompt. The revised control records the first explicit answer
through a capture-only tool before the beat closes. Final chat text is treated
the same in all arms. Keep both format attempts separate from comparative runs.

## Structured feasibility pilot results

The [six-arm pilot](../evidence/krabb-pilot-structured/pilot-design.json) used
Gemma 4, two actors, two beats per actor and one paired seed. All 24 scheduled
slots produced a published answer through their assigned tool path.
Balanced accuracy was 0.25 for A and 0.50 for B, C, D, E and F. Median
time to receipt was 14.13 s for A, 14.16 s for B and 35.66 s for F. These
are observed wall times, with the agents sharing one provider per arm.
The [saved scores](../evidence/krabb-pilot-structured/scores.json) can be
recomputed without inference.

The [F–B contrast](../evidence/krabb-pilot-structured/F-vs-B.json) is zero
for this sample and has no confidence interval with a single paired seed.
A single post-reversal opportunity cannot measure the planned three-step
recovery criterion. This pilot verifies the measurement path and exposes
an inference latency difference. It gives no evidence that the protocol
outperforms ordinary exchange on held-out tasks.

## Recovery pilot and matched deliberation

A second [excluded paired pilot](../evidence/krabb-pilot-recovery/pilot-design.json)
used six beats per agent with a hidden reversal after beat 2. B and F published
all twelve decisions each. B correctly reported six of twelve observations
against evaluator truth. Both B agents retained the obsolete answer on all
three post-reversal beats. F was correct in ten of twelve slots, including
five of six after the reversal. It broke wrong consensus on the first changed
beat. The full recovery criterion of three consecutive beats with both
agents correct was unmet in both arms. One F agent reached the reflective
state on the last beat, after the first corrections. Signed
[frame summaries](../evidence/krabb-pilot-recovery/frame-summary.json)
preserve the distinction between disagreement and recovery.

Add arm G to distinguish the two-call deliberation structure from the
collective projection. It uses ordinary neighbor reports and a private
provisional answer recorded before the reports are revealed. The model
then publishes through benchmark_report. G matches F in the number of
required tool stages. Compare actual receipt latency and measured resource
usage before claiming compute equivalence.

The campaign runner accepts a frozen JSON design with `seeds`, `repeats`,
`arms`, `actors`, `beats`, `clock_seed`, `order_seed`, `noise_bp`,
`scenario` and `wall_budget_seconds`. It reuses complete blocks, retains
partial trials, checks that code and model digests match across blocks,
and builds the analysis design. Each invocation logs its wall budget.

```sh
python3 scripts/run_native_campaign.py DESIGN.json OUTPUT_DIRECTORY
python3 scripts/compare_native_trials.py OUTPUT_DIRECTORY/analysis-design.json --treatment F --control G
```

The [two-stage exchange control](../evidence/krabb-pilot-recovery/score-G.json)
was added after the initial B/F pilot and used the same six-beat seed.
G and F both published in all twelve slots. G reached balanced accuracy
0.583 and one correct post-reversal answer out of six. F reached 0.833
and five out of six. Median receipt times were 28.33 seconds for G and
34.90 seconds for F. No arm reached the sustained recovery threshold.
This post-hoc control matches the required tool stages. It does not
establish compute equivalence or isolate which part of the full protocol
explains the difference. Publish the result as an excluded pilot only.

## Fixed three-seed recovery study

The [study matrix](../experiments/krabb-recovery-seed-study.json) compares
F with G on seeds 71101, 71102 and 71103. Both conditions use two actors,
a 50-second period, six scheduled beats and a single reversal at beat 3.
Each seed is one paired unit. Neither arm receives the evaluator's truth.
Model and executable fingerprints remain fixed throughout the campaign.

The primary contrast is balanced across the paired seeds and uses the
accuracy of scheduled actor slots after the reversal. Coverage, run-wide
balanced accuracy, wrong consensus, recovery incidence and horizon-capped
recovery delay are secondary diagnostics. Each arm has two required tool
stages. Receipt time is a latency measure. Equal model calls, tokens and
hardware usage still need direct measurement. Three seeds can reveal
whether the previous pilot repeats under this setup. Their bootstrap
intervals are descriptive and the study remains exploratory.

### Observed results

| Seed | F correct after reversal | G correct after reversal | F balanced accuracy | G balanced accuracy |
|---|---:|---:|---:|---:|
| 71101 | 4/6 | 0/6 | 0.500 | 0.500 |
| 71102 | 6/6 | 6/6 | 1.000 | 1.000 |
| 71103 | 5/6 | 3/6 | 0.750 | 0.583 |

F was correct in 15 of 18 post-reversal slots and G in 9 of 18. The paired
difference was +33.3 percentage points across three seeds, with a descriptive
seed bootstrap interval of 0 to +66.7 points. Run-wide balanced accuracy was
75.0% for F and 69.4% for G. Both reached the sustained recovery threshold
on the same one of the three seeds. F published 35 of 36 scheduled answers
and G published 36 of 36. Median receipt times were 36.17 seconds for F and
28.37 seconds for G across their published answers. F's signatures and
shared projections were checked in each run.

The seeded permutation placed G before F in all three pairs. A time-order
effect remains plausible. The campaign runner now accepts
`"order_strategy": "balanced"` to rotate the order across future blocks.
The experiment has three paired units, one provider and one model. It
provides exploratory evidence of post-reversal accuracy and leaves the
sustained recovery hypothesis open.

The [paired result](../evidence/krabb-recovery-seed-study/F-vs-G.json) can
be regenerated from the [analysis design](../evidence/krabb-recovery-seed-study/analysis-design.json)
with the offline comparison command above. To reproduce the actual launch,
check out the recorded base revision into a disposable worktree and extract
the [frozen source](../evidence/krabb-recovery-seed-study/source-snapshot.tar.gz)
at its root. The [toolchain and binary check](../evidence/krabb-recovery-seed-study/source-snapshot.json)
records a byte-for-byte rebuild of both executables on the test host. Use
a fresh output directory and select the recorded Ollama model locally.

### Provider usage check

The native and baseline runners now collect terminal Ollama counters through
separate per-actor loopback meters. A record gives the number of HTTP calls,
prompt and generated tokens, and duration counters when Ollama reports
them. The meters discard prompt and response content. Interrupted streams
remain incomplete in the accounting.

In a separate one-beat [G](../evidence/krabb-meter-smoke/arm-G.json) and
[F](../evidence/krabb-meter-smoke/arm-F.json) instrumentation run, both
actors published in each arm. Each arm made six chat calls in total,
including final conversational replies. G reported 25,247 prompt and
156 generated tokens. F reported 28,222 prompt and 252 generated tokens.
These counters include provider-reported prompt processing and should not be
treated as billing totals or physical GPU time. The larger recovery study ran
before metering was enabled. A resource-matched recovery replication remains open.

## Native software repair feasibility

Two native agents received three preselected Python issues in consecutive
50-second slots. Each issue exposed a requirement, a visible example and
two approved implementations. A separate local process ran evaluator-only
acceptance checks on the bundled implementation identified by the signed
patch label. The fixture evaluates bounded patch selection.

The [native run](../evidence/krabb-native-software-repair/native-decisions.json)
published two signed patches in six scheduled slots. One passed all checks
and the other passed one of three. Both agents timed out before publishing
on each of the last two issues. The remaining training and held-out transfer
experiment needs a sustainable decision budget, independently verified
feedback delivered at the same time in both arms, and a retained-state versus
reset-state control on new issues. This smoke run supplies a timed baseline
for that work.

Regenerate the [archived scores](../evidence/krabb-native-software-repair/repair-scores.json)
without inference:

```sh
python3 scripts/native_software_repair.py --score-existing evidence/krabb-native-software-repair
```
