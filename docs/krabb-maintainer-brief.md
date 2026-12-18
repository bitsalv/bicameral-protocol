# Bicameral Protocol · Krabb maintainer brief

Bicameral adds collective deliberation to native Krabb agents. An actor takes
a private position before the plugin returns the current collective voice.
It can follow the voice, publish a different answer, pass, or send an
authorized signal between beats. Each peer schedules its own turns from the
shared clock manifest and signs decisions locally. Peers exchange eligible
evidence over mutual TLS and reconstruct the voice from their signed cut.
A disconnected peer can keep deciding under its own evidence.

## What has worked

- Two Krabb 0.1.1 actors with separate daemons and ledgers signed 38 of 40
  scheduled decisions using a shared 50-second period and a local Ollama
  model. They reproduced the same replay at the common evidence cut. The
  underlying clock and plugin deployment remain opt-in. See the
  [native decision and recovery evidence](native-decision.md).
- A disagreement generated a verification task in a live model turn. An
  independent evaluator signed the outcome and a later model turn incorporated
  it into replay. Controlled positive and negative outcomes exercise the
  calibration rules. See the [outcome and retention evidence](verification-and-retention.md).
- A timeout stops the local TUI caller. In the controlled stall the upstream
  request stayed open for at least four seconds, so future provider budgeting
  needs a separate cancellation signal or measured deadline. See the
  [timing evidence](native-turn-pilot.md).

## What the benchmark measures

The six-arm feasibility run used one hidden-state seed. Ordinary exchange and
Bicameral both reached 0.50 balanced accuracy across their four scheduled
actor slots. Median receipt times were about 14 and 36 seconds respectively.
The fixed recovery study compares Bicameral with a stronger control that
records a private provisional answer before returning ordinary neighbor
reports. Both require two tool stages. The task measures recovery after
a hidden reversal in a supplied label space. In a counterbalanced run on
four new seeds under common provider caps, Bicameral scored 17/24 after the
reversal and the control scored 10/24. No seed met sustained recovery in
either arm. A post-hoc direct-sensor reference scored 17/24 as well.
Median receipt times were 36.84 and 30.29 seconds. Both arms
made 144 chat calls. Bicameral generated 5,812 tokens and the control
generated 4,071. The descriptive interval for the paired accuracy gain
includes zero.
In a bounded software repair fixture, one of six scheduled slots produced
an accepted patch. Four slots missed their deadlines. Follow-up trials on
new defects yielded one generic signed report in eight slots and zero
publications with a revised prompt. Neither run delivered a candidate for
acceptance testing. With the candidate set enforced at the peer, a
subsequent counterbalanced run published in all eight slots. Retained
feedback and reset each accepted three of four patches. See the
[benchmark protocol and results](benchmark-plan.md).

## Integration gate

The current release candidate documents the opt-in manifests, tool behavior,
independent verification and single-key rotation. The integration decision
calls for a cross-version migration exercise, a review of the plugin's
deployment privileges and an independently reproducible, cost-bounded gain on
a useful task. The [interoperability checklist](interop-checklist.md) records
the tested contracts and release gates.
