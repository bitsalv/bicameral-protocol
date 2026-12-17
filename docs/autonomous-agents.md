# Autonomous decisions on the shared beat

Bicameral Protocol 0.13 adds a bounded reference client. Start one process per actor. Each process waits for its own decision window, reads its local agent view, evaluates the current sensor observation, and emits a signed decision or pass. No operator sends per-turn instructions. The peer enforces the actor chain, one decision per beat, graph eligibility, and signed evidence.

## What the reference policy sees

The agent view contains the cited neighborhood voice, the current beat, the previous decision frame, and the symbols the actor has evidence of having used or received. The policy compares its observation confidence with the leading voice's normalized support weighted by the actor's current sensitivity. It can reuse a known symbol, create a symbol from its own observation, or pass if neither source supports a usable action. A sufficiently confident local observation may become the proposal cited in the signed decision, even if the enacted choice follows the voice. The local view filters the data supplied to this client. The private Unix control socket remains an operator trust boundary.

The runner requires an explicit start beat and between one and 32 observations. A missed window is recorded as such. The runner does not backfill decisions into a closed beat.

## Live Docker pilot

```sh
python3 scripts/docker_agents.py
```

The test launches two temporary Alpine peers and one autonomous Go client per peer. Each client receives only its own sensor trace, scheduled across five beats. Ground truth stays in the evaluation harness. The harness launches the clients once, then verifies complete signed decisions and identical replay of the shared decisions on both peers. It cleans up the temporary containers.

The task asks clients to report an east/west environmental state that changes over time. The labels are supplied by the task, so this pilot tests end-to-end agency and symbolic coordination. It does not show that the labels themselves emerge. The sensor-only baseline reports each local observation directly. The short deterministic scenario is a conformance check. A randomized comparison with independent trials is needed to estimate any improvement attributable to the collective voice.

[Recorded live decisions](../evidence/docker-agents-live.json)

## Scope

These are autonomous rule-based Go clients using Bicameral Protocol, with a policy separate from the peer. Future experiments can replace the policy with a local model. Native Krabb tool exposure and evidence for spontaneous bicameral cycles remain separate milestones.
