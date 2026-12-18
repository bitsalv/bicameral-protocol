# Does Bicameral Protocol help Krabb agents?

## Prospective study

**Revised 18 December 2026 · Proposed design, pending excluded pilots and registration.** This section governs future trials. The completed campaigns below retain their original definitions, seeds, eligibility and scores. The [roadmap](implementation-roadmap.md#active-roadmap--18-december-2026) specifies implementation order. The companion Metaweights literature map uses the same reference IDs.

### What the current evidence permits

A post-hoc check of the four paired [restart trials](../evidence/krabb-budgeted-recovery-restart/analysis-design.json) gives the following counts. Read the raw sensor from each actor's observations, join by seed, actor and zero-based beat, and resolve the published label through [the scorer](../scripts/score_native_trial.py). The two-stage control is G. F here means the historical uncalibrated treatment.

| Seed | Order | Correct after change, sensor / F / G | Correct sensor changed to wrong by G after change | Of those, equal to neighbor's previous report |
|---|---|---|---:|---:|
| 72313 | GF | 3 / 4 / 3 | 0 | 0 |
| 72319 | FG | 4 / 4 / 1 | 3 | 3 |
| 72337 | GF | 5 / 4 / 5 | 0 | 0 |
| 72341 | FG | 5 / 5 / 1 | 4 | 4 |
| Total | | 17 / 17 / 10 out of 24 each | 7 | 7 |

For the last column, join the other actor's published answer at beat t−1 with each affected slot at t ≥ 3. This exploratory coincidence occurs on two seeds with a binary vocabulary. It cannot establish exposure, copying, causality or a population rate. The assigned sensor may differ from the agent's provisional judgment. The comparison motivates a randomized exposure test. All four seeds remain excluded from confirmatory work.

### Cross-source probe

Test one prediction of the bicameral thesis before scaling the swarm. Can acquiring a symbol from A change a recipient's later reliance on B, even when A is absent from the current advice? [Metacognitive social learning, R03](https://pubmed.ncbi.nlm.nih.gov/26778808/) motivates this distinction. [R42](https://arxiv.org/abs/1903.05168) and [R33](https://arxiv.org/abs/2610.35930) motivate intervening on the listener's inputs.

1. Generate paired lawful histories in separate disposable meshes. Give founder A high or low sensitivity through controlled prior exchanges. Deliver the same label to the recipient. Verify inherited values and the recipient's subsequent frame by independent replay. Ensure A's old advice is outside the current voice while its symbol still contributes to inventory. Use another actor B as the current adviser. If the profile cannot realize these conditions, record that failure and implement a versioned experimental profile before interpreting the probe.
2. Hold B's record, current recommendation, private observation, confidence, feedback, opportunity, menu and model settings fixed. Keep the receiver's reflective state and all other visible fields matched. Normalize opaque IDs solely for audit comparisons. Reject unintended visible differences before unblinding outcomes. Never edit signed events. A separate randomized display-only check can diagnose interface sensitivity but cannot establish inheritance.
3. Record an unaided answer before revealing advice. Use paired isolated sessions with matched pre-exposure views. Randomize high/low order, swap option positions across blocks and include identical-view repeats, no-advice and sham-history controls. Never instruct the model to agree. Balance truth so following B helps in half the designed conflict cases and hurts in half. Keep agreement, missing and pass cases in the full slot table.
4. Primary mechanism endpoint is the paired difference in the probability of choosing B under high versus low inheritance on assigned conflict probes, with every scheduled probe in the denominator. Report observed private disagreement separately to avoid selecting on a post-assignment variable. Confirm the pre-exposure answer distribution is comparable. Estimate variability across independent history seeds. Report both the rendered-weight difference and the downstream choice difference.
5. For eligible disagreements, report **rescue** as corrected private errors divided by wrong private judgments with correct advice. Report **harm** as spoiled correct judgments divided by correct private judgments with wrong advice. Show numerators, denominators, other answers, passes and misses. Mark empty denominators undefined. A higher uptake rate with unchanged utility demonstrates behavioral influence only.

### Conditions and controls

Keep A–F as defined below. Version every intervention in the design, receipts and analysis. Historical F omitted the optional feedback mission. Reserve **F+** for the prospective complete condition with eligible proposals, inherited sensitivity, reflection, independently attested feedback and specified source-score visibility. F+ is a planned study label. It has no implicit CLI alias. A launcher must reject unsupported conditions.

| Control | Implementation and reason |
|---|---|
| Raw and vote | Publish the raw private reading offline. Separately score a majority of independent Krabb provisional answers with abstentions excluded and ties or no votes scored as misses. Compare this single group answer with the same decoder on F+ answers. Keep actor-level scores separate. [R23](https://arxiv.org/abs/2508.17536) |
| A and A-budget | Native independent agents with equal opportunity and the same local feedback eligibility. Give A-budget additional private checks or samples with a fixed aggregation rule under the measured treatment budget. |
| G | Staged ordinary reports with provisional judgment, identical timing, action menu, answer encoding, evidence horizon and resource accounting. Retain the original G runner as a historical comparator. Version the matched variant G2. |
| C and tracker T | C exposes matched evidence and retrieval. T estimates per-source accuracy from eligible delayed checks and selects the best available report including self. Use a neutral Beta(1,1) prior, multiply excess counts by 0.9 per elapsed beat, count each verified origin once per task, break ties by a seeded permutation. Include a memory-plus-confidence comparator on transfer tasks. [R30](https://aclanthology.org/2026.findings-emnlp.1753/), [R45](https://www.jmlr.org/papers/v8/kolter07a.html), [R50](https://arxiv.org/abs/2605.22721) |
| Component interventions | D freezes authority as a bundle. Separately permute founder weights within matched strata, suppress reflection alone, withhold feedback alone, or hide per-source scores alone. Replay unchanged history in shadow where possible. Keep an unmodified F+ anchor. Match graph and exposure before changing topology or phase. |

Report F+ against T using the same delayed information. If the protocol learns only from disagreement-selected outcomes, give T exactly those eligible checks in a matched diagnostic. In a separate equal-access experiment sample checks independently of disagreement with a fixed randomized schedule for all arms. Log propensities, missing outcomes and evaluator delays. Never grant one arm privileged labels. Distinguish algorithm-only offline comparators from agents that incur inference costs.

### Five-agent experiments

**Excluded starting design.** Use five isolated Krabb instances, a complete graph for the first study, 40 beats indexed 0–39, intervention at 20, and twenty subsequent opportunities. Start with one seed for capacity. Each arm schedules 200 slots. At three calls per slot this permits 600 calls per arm. At a 50-second period the nominal duration is 33 minutes 20 seconds per arm before setup. Measure actual contention before fixing the period. If hardware cannot keep up, lengthen the common period on a new excluded block. Keep deadlines fixed within a block.

| Setting | Intervention | Prespecified interpretation |
|---|---|---|
| Source drift, first utility study | Draw a balanced, persistent binary state sequence independently of the source change, with no state flip at beat 20. Correctness probabilities for five randomly assigned roles change from (.95,.80,.70,.55,.30) to (.25,.80,.70,.55,.95). Use independent noise conditional on truth. | Can past authority move away from a formerly competent source? Track lag to the new best source and performance against T. Include a variant with all reliabilities above chance to separate discounting from inversion. |
| Environmental reversal | Invert the hidden state at 20 with stable source reliabilities. Counterbalance label direction. | Distinguish stale conventions from changes in who is competent. |
| Stationary and misleading majority | Hold state and reliabilities stable for the stationary control. Separately give three agents one shared erroneous input for a fixed interval, with two independently correct sources. Compare with three independent errors of matched marginal rate. | Measure false reflection, minority rescue, error cascades and effective origin count. Test a ring, hub and partition later. [R18](https://arxiv.org/abs/1309.6687), [R36](https://pubmed.ncbi.nlm.nih.gov/40367164/) |
| Complementary information | Distribute five independent private bits. The common target is their majority. Allow a fixed collection phase and one scored decision per episode. Reserve unseen bit patterns and swap roles. | Test amplification over independent agents and a deterministic vote of private bits. The latter is a ceiling with full delivery. Report message loss. |
| Symbol formation | Randomize an initially unassigned vocabulary and hold out referents and receiver pairs. Compare content masking, label permutations and ancestry interventions. | Claim emergent meaning only with transfer and a measurable listener effect. |

For the drift fixture, keep displayed confidence constant and conceal role assignments and intervention times. Give every arm the same feedback delay, initially two beats. Bind each check to its original target time and source report. A fresh observation of a changed world cannot grade an old report. Use a new versioned evaluation fixture if the existing recheck cannot attest that target. Missing outcomes remain unknown. Stress biased feedback separately.

### Held-out decision

- **Primary utility endpoint.** For drift, use post-change balanced accuracy across scheduled actor slots for F+ minus A-budget, averaged within seed. Require both classes after the change by construction. For constant-state windows use scheduled accuracy, with direction counterbalanced across seeds. Evaluate F+ minus G2 and T in a prespecified hierarchy after the primary contrast. Report all estimates even when the hierarchy stops. A claim about inherited authority additionally requires the controlled probe and inheritance intervention.
- **Recovery.** With five agents require at least four correct for three consecutive opportunities. Report onset, confirmation, first correct minority, fraction confirmed and restricted waiting time through opportunity 20. Count the first changed opportunity as 1. For unconfirmed runs cap waiting at 20 and flag censoring. Never infer speed from confirmed cases alone. Record wrong-consensus runs, authority concentration, exposure age, clock skew and time spent reflective. Low entropy alone says nothing about correctness.
- **Budget.** Meter calls, input/output tokens, wall time, queueing, late streams, energy or accelerator time where available. Pilot a fixed budget ladder for A-budget and F+ and compare within overlapping realized cost ranges. Fix the cost unit, acceptable mismatch, common grid and interpolation rule in advance. No extrapolation or retrospective removal of expensive failures. If usage does not overlap, restrict claims to equal ceilings. [R74](https://arxiv.org/abs/2407.01502)
- **Freeze before launch.** Register source and model digests, hardware, task generator, hidden seed commitment, actor roles, period, observation and feedback rules, arm versions, all thresholds, randomization, maximum spend, rerun policy and analysis code. Run both orders for each paired seed in randomized order with fresh homes and equal warm-up. For larger sets use balanced rotations within seed. Average repeats within seeds. Determine sample size by resampling excluded paired pilot differences for 90% power at the chosen useful effect and two-sided 5% level. Check sensitivity to larger variance. Underpowered campaigns stay exploratory.
- **Decision rule.** Before seeing held-out outcomes, record the smallest useful gain, stationary noninferiority margin, maximum harm, cost and coverage limits with the intended use case. Require the paired 95% lower bound to clear the useful gain against A-budget, positive added value against G2 and scrutiny against T, plus stationary, safety and cost gates. Control multiplicity within additional claim families with Holm adjustment. A wide interval is inconclusive. A narrow interval excluding practical gains warrants narrowing the claim. Repeat on a second deployment and model family before proposing general use.

### Autonomous work after the mechanism study

Give each peer a fixed initial mission. Compare endogenous proposals with a fixed queue under equal opportunity and spend, crossed with retained versus reset signed history. Use a new issue family for transfer, hidden executable tests and an evaluator unable to alter the agents. Separate fixed candidates from generated patches. Count unique verified fixes per budget, harmful regressions, duplicate effort, idle beats and human intervention. Compare a retained verbal summary to separate recall from an effect of symbol history. [R54](https://arxiv.org/abs/2303.11366), [R56](https://arxiv.org/abs/2310.01798) and [R77](https://arxiv.org/abs/2310.06770) motivate the controls. Require held-out improvement and no unacceptable regressions before using the term self-improvement.

## Evaluation principles and earlier designs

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

## Original condition definitions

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

This was the first recovery study. The prospective design now starts with the cross-source probe. First let a stable pattern form. Reverse the relevant condition without announcing it. Repeat with an initially misleading majority, a valid minority source, temporary network partitions and a no-change control. Separate sensor reliability changes from state reversals. Fix the time of each intervention before launch. Agents must receive enough independent evidence to make recovery possible.

**Primary recovery measure** — Proposed pilot rule: count scheduled opportunities after a reversal until the first three consecutive opportunities with at least 75% of actors correct, counting missed slots in the denominator. Record elapsed time too. With two actors this requires both to be correct. Freeze the threshold and horizon before held-out runs. Report non-recovery by the horizon, restricted mean waiting time and the full recovery curve. Keep censored runs in the analysis. The trial report includes both the onset of a qualifying streak and the
scheduled beat on which the third consecutive success confirms recovery.
The restricted waiting-time estimate uses confirmation and caps
non-recovery at the observed horizon.

**Diagnostics** — Measure the fraction of opportunities where at least 75% adopt the same wrong answer, longest such streak, time to the first correct minority report, time to propagate it, dissonance, reflective occupancy and transitions, subsequent recovery of authority and concentration by evidence origin. Plot entropy of symbol use with its sample size and vocabulary, answer diversity and accuracy. Low entropy can coexist with unanimous error. Count spontaneous transitions separately from injected proposals.

## Task C · Autonomous work and improvement

Use an isolated, resettable software fixture with known defects, visible checks, hidden acceptance tests, fixed compute and a bounded action set. No deployments or external writes. Give one persistent mission at startup. Make observations available through Krabb. Log the causal sequence from a trace to a proposed task, action, independent test result and future decision. Prevent agents from editing the evaluator or its hidden tests. Retain every attempted task and its cost.

Measure verified defects resolved per fixed budget, regressions, redundant tasks, time without useful work and human interventions. For learning, compare retained state with reset state on matched **new** problems at multiple checkpoints. Freeze the underlying model and tools. Keep test feedback timing equal across arms. Distinguish improvements caused by repeated attempts on one fixture from transfer to unseen work. Reserve the term self-improvement for reproducible gains on new work at comparable cost.

## Run order and analysis

1. **Validate controls.** Use synthetic fixtures to verify visibility, time eligibility, correct scoring of misses, phase offsets, frozen authority, disabled feedback, repeated ancestry and independence of random streams. A single agent with exchange disabled should see no neighbor evidence. The same seed must produce the same exogenous stream across arms. Derive separate task, topology, clock, order and model seeds wherever supported. Log stochastic provider behavior when seeding is unavailable.
2. **Estimate feasibility.** After the native 40-slot integration gate, run a small excluded pilot. The original proposal used four actors. Follow the five-actor capacity design above for new work. Start with one seed and measure cost before expanding. Treat one slot as potentially several inference calls. Estimate time, tokens, queueing and storage from measured calls. Adjust pilot size to available capacity and keep it separate from the main study.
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

## Budgeted recovery replication

The [frozen design](../experiments/krabb-budgeted-recovery.json) pairs four
new seeds on a single local model with two actors and six 50-second slots.
It alternates the order of F and G across consecutive seeds. Both conditions
receive the same number of slots, a per-actor run limit of 18 admitted chat
requests, a 192-token generation limit per request and the same configured
context length. The broker records cap refusals and returned token counters.
Actual processing can differ because the retrieved data and generated
outputs differ across arms. A per-run request budget can be used unevenly
across slots.

An interrupted first attempt finished only G on seed 72313. The replacement
campaign used a new output directory and reran both arms of the same block.
The recorded revision and [script overlay](../evidence/krabb-budgeted-recovery-restart/source-overlay.tar.gz)
preserve the two launcher files that differed from that revision at dispatch.
The [manifest of the overlay](../evidence/krabb-budgeted-recovery-restart/source-overlay.json)
also lists hashes for the Krabb executable, its daemon and the provider
and TUI binaries. Results remain exploratory with four paired seeds on one
model and one host.

```sh
python3 scripts/run_native_campaign.py experiments/krabb-budgeted-recovery.json OUTPUT_DIRECTORY
python3 scripts/compare_native_trials.py OUTPUT_DIRECTORY/analysis-design.json --treatment F --control G
python3 scripts/report_budgeted_campaign.py OUTPUT_DIRECTORY
python3 scripts/report_native_frames.py OUTPUT_DIRECTORY
```

The [repeated-reversal engineering design](../experiments/krabb-repeated-reversal.json)
uses one native condition on twelve slots per actor, with reversals at
beats 3, 6 and 9. Comparative effect estimates require an additional control.
The [run](../evidence/krabb-repeated-reversal/resource-report.json) published
all 24 decisions and was correct in 15 slots. It repeated the private
sensor label in every slot. At least one actor was correct on the first beat after each
reversal. None of the three recovery windows contained three consecutive
beats with both actors correct. In [signed replay](../evidence/krabb-repeated-reversal/frame-report.json)
Anna entered reflection at beat 4 and exited at beat 11. Bruno entered
at beat 9.

### Budgeted replication results

| Seed | Order | F correct after reversal | G correct after reversal | Sustained recovery |
|---|---|---:|---:|---|
| 72313 | G then F | 4/6 | 3/6 | Neither arm |
| 72319 | F then G | 4/6 | 1/6 | Neither arm |
| 72337 | G then F | 4/6 | 5/6 | Neither arm |
| 72341 | F then G | 5/6 | 1/6 | Neither arm |

Both arms published in all 48 of their scheduled slots. F scored 17/24
after the reversal and G scored 10/24. Across four seed pairs the mean
difference was +29.2 percentage points, with a descriptive seed bootstrap
interval of 0 to +58.3 points. Mean run-wide balanced accuracy was 68.8%
for F and 58.3% for G. The seed 72337 favored G after the reversal. Both
conditions reached zero sustained recoveries across four seed pairs.

Direct publication of the supplied private sensor readings would have
scored 33/48 overall and 17/24 after the reversal, matching F at both
endpoints. This is a post-hoc deterministic input reference from the
archived streams. The model-based independent condition is a separate
experiment. The observed advantage of F in this campaign is relative
to the tested ordinary-exchange agent. F repeated the assigned reading in
46 of 48 slots. Of its two changes, one corrected a sensor error and one
replaced a correct reading with an error. G changed 11 readings, including
three corrections and eight new errors. The two F-first pairs account for
the net post-reversal gain. The G-first pairs cancel, and each order
contains different seeds. This sample leaves an order effect unresolved.

Each arm completed 144 chat calls with no recorded budget refusals or
generated-token cap violations. F used 677,329 prompt tokens and 5,812
generated tokens. G used 610,366 prompt tokens and 4,071 generated tokens.
Median published-receipt latency was 36.84 seconds for F and 30.29 for G.
The first control block loaded the cold model. These measurements describe
actual reported provider usage under a common cap.

All F events were signed and independently verified. Replay showed three
entries into reflection across eight actor runs, all after the reversal.
Both actor runs in seed 72319 stayed outside reflection while F improved
post-reversal accuracy relative to G. The experiment evaluates the complete
protocol against an ordinary exchange control. Attribution to an
individual mechanism remains open.

The [paired metrics](../evidence/krabb-budgeted-recovery-restart/F-vs-G.json),
[resource report](../evidence/krabb-budgeted-recovery-restart/resource-report.json)
and [signed reflection report](../evidence/krabb-budgeted-recovery-restart/frame-report.json)
are generated by the commands above. Both campaign designs provide
exploratory evidence from one host and one model. The useful effect size,
compute-matched operating point and sustained recovery remain open.

## Retained feedback and reset feasibility

Two new issues each used a matched retained-feedback and reset trial, with
two actors in each trial and an opposite order for the two issues. Both
conditions started with fresh native sessions and ledgers. The retained
condition received a short local report of its own earlier evaluated patch
and signed acceptance status. The reset condition received no prior report.
The benchmark verifies the archived training decisions and independently
reruns their acceptance checks before supplying feedback. Hidden acceptance
examples remain in the evaluator. This tests explicit recall of verified
task feedback. Distributed retention across an ongoing native journal is
a separate research condition.

In the [first transfer run](../evidence/krabb-repair-transfer/result.json),
only one of eight scheduled slots published, from the reset arm. It
published the generic label `repair` and supplied no approved candidate
for acceptance testing. All four retained slots and three of the four
reset slots missed publication. Coverage was too low to estimate the
effect of retained feedback. The project keeps this result as an engineering
failure and records the [concise-prompt troubleshooting run](../evidence/krabb-repair-transfer-concise/result.json)
separately. The concise repeat published zero of eight scheduled slots.
The provider logs contain unfinished requests, and wall-clock gaps between
blocks exceeded the planned spacing. The repeat supplies an additional
failure trace under the tested runtime conditions. It cannot isolate the
effect of prompt wording or of retaining feedback.

## Stationary engineering check

A [four-beat native run](../experiments/krabb-stationary.json) kept the hidden
state fixed and retained noisy private readings. Bicameral published all
eight slots and scored six correct. The direct readings would have scored
five. Anna kept the same published label. Bruno switched twice. Neither
actor entered reflection. This single trajectory records churn with a
fixed hidden state. An effect estimate requires a paired control and
additional seeds. See the [usage report](../evidence/krabb-stationary/resource-report.json)
and [signed replay](../evidence/krabb-stationary/frame-report.json).

Repair grants now restrict signed decisions to the operator-approved
candidates and an explicit pass. The
[live grant check](../evidence/krabb-repair-grant-live.json) independently
verified signatures on one approved choice and one pass. It also checked
that the peer rejected the generic label, an unavailable choice and an
out-of-scope signal without changing the journal. In the following
[native model smoke](../evidence/krabb-repair-authorized-smoke/score.json),
both actors published approved patches in about 24 and 27 seconds. Both
patches passed the fixture's three evaluator-only checks.

### Retained feedback with the corrected grant

The [corrected paired run](../evidence/krabb-repair-transfer-authorized/result.json)
kept the 50-second deadline, both new issues, the counterbalanced order and
the provider caps. It used the concise prompt and enforced the approved
candidate set at the signing peer. All eight scheduled slots produced
signed approved candidates. Both conditions passed three of four
acceptance opportunities. Address normalization passed in both slots for
each arm. SKU normalization passed one of two slots for each arm.
The repaired workflow completed the bounded task. This sample leaves
open whether feedback improves outcomes across new kinds of work or
through retained collective state.
