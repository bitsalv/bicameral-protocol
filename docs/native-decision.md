# Native Krabb decisions

In the v0.15 pilot the operator starts a peer and provisions a new named Krabb session for a single actor, mesh and open beat. The plugin advertises `bicameral_listen` and `bicameral_decide` only when the trusted launcher sets `BICAMERAL_NATIVE_INSTANCE` and `BICAMERAL_NATIVE_MESH`. Krabb supplies the host session and turn separately from model arguments. The peer binds the turn on the first successful listen.

The model receives the actor's observation, effective voice weight, available choices and an opaque view identifier. The peer fixes the cut, inventory and choice mapping when it creates that view. It holds the signing key. Signals on the same actor chain can make the snapshot stale. In that case the peer requires a new listen before accepting a decision. A late imported neighbor event does not change the frozen cut.

`native-grant MESH SESSION JSON` is an operator procedure over the existing local socket. The JSON names the actor, target, beat and observation. Provision each session once. Discard its conversation after use if retention is unnecessary. The peer retains grant records under its local `meshes/native` directory to prevent session reuse and support retries. This pilot needs an explicit retention design before continuous operation.

Before signing, the peer persists the chosen option under its existing dispatch lock. If the process stops between saving the intent and writing the event, the same request can resume while the beat remains open. If the event has already been saved, the peer reconstructs the receipt from the journal and matches the canonical event body to the stored intent. This covers a lost reply and ordinary peer process restart. A competing choice cannot replace the persisted choice. After the deadline, an authorized retry can recover a receipt for a matching event that already exists.

The experiment runs in a dedicated Krabb test home with the TUI and Ollama plugins. The model must be limited to the scoped tools. The Unix control socket remains an operator trust boundary. Processes with the peer's OS identity and socket access have operator authority. Any installation exposing shell or file tools that reach that socket, launcher, grants or signing keys needs a separate OS boundary before enabling native writes. The pilot has no model-executed external actions.

## Reproduce

```sh
make test
sh scripts/protocol_conformance.sh
python3 scripts/krabb_native_commit.py
```

Set `KRABB` and `KRABB_HOME` as for [the timing pilot](native-turn-pilot.md). The harness copies the template to a temporary home. It verifies the real model's two tool calls, the signed fixture, rejection of a signature-only mutation, a conflicting selection and a foreign context. It retries the original selection after a peer restart. The Go regression also exercises expiry, unavailable actions, a stale view and simultaneous choices.

The model's enacted decision uses the A/B/C choice set. With `RequireJudgment`,
the peer withholds the voice until the session calls `bicameral_observe` and
records an immutable judgment with `bicameral_judge`. The observation response
contains local labels without neighborhood tallies. The model can abstain.
The test harness uses a fresh named conversation. Its private options may
include labels learned on earlier beats.

A judgment can become the proposal of a published decision if the agent has
signed evidence for the label and the cited voice has a unique leader. With
distinct symbol IDs carrying the same label, the pilot omits the proposal to
avoid recording a false disagreement. New labels without signed ancestry and
passes omit proposals. This uses the existing meta/0.1 wire encoding.

The optional `bicameral_signal` tool can share the granted observation with the
configured neighbor once per session, including after a decision within the
same open beat. It needs a bound session and turn, and signs a directed event
with an empty cut. Retries reuse that event. A signal issued after a view can
make the decision snapshot stale. A signal affects the recipient's inventory.
A later eligible decision can bring its symbol into the voice.

`scripts/krabb_native_swarm.py` starts two local actor processes on separate
Krabb daemons and authenticated peers. Each actor calculates its wake-up
locally from the shared manifest and provisions one session per beat.
The finite sensor streams and local clock are supplied by the test. The two
Krabb processes share an Ollama server and machine clock.

The [recorded run](../evidence/krabb-native-commit-live.json) reached listen in 6.28 seconds and returned the peer receipt in 13.25 seconds from submission. The full response took 15.79 seconds. This sample uses Krabb 0.1.1 and local Gemma 4 on the opt-in 45-second clock.

## Milestone evidence

- [Private judgment with live Gemma](../evidence/krabb-native-judgment-live.json)
  records `east` judged before exposure to the neighborhood's `west` voice.
  The signed proposal yields 3000 basis points of dissonance. The neighborhood
  and observation are controlled inputs. The result is one model turn.
- The independent Node recovery vector gives disagreement scores 3000, 5100
  and 6570, then agreement scores 4599, 3219 and 2253. Reflection halves voice
  authority and the final agreeing proposal restores it to its starting value.
- The [two-peer native smoke run](../evidence/krabb-native-swarm-smoke.json)
  produced four verified decisions over two beats per actor, all shared with
  equal projections. The [separate Docker transport fault run](../evidence/krabb-native-transport-faults.json)
  verified partition recovery, persistence across restart and rejection of an
  uncredentialed client. The transport test drives the peer through operator
  calls.

The [40-slot native run](../evidence/krabb-native-swarm-40-live.json) used the
two-call inline observation path and a 50-second period. The two independent
actors produced 38 signed decisions, 19 each. Bruno missed beat 2 and Anna
missed beat 19. All published events replicated with equal voice and frame
projections and no duplicate actor slots. The engineering coverage target
was met. The [four-call pilot](../evidence/krabb-swarm-four-call-failure.json)
was stopped after the coverage target became unreachable, with eight decisions
in its first twelve slots. Both runs shared a model server and machine clock.

In the [native outage run](../evidence/krabb-native-fault-run.json), Anna's
peer was offline for most of beat 0. Bruno signed during the outage. After
Anna's peer resumed, both agents signed beat 1 and both peers reconstructed
the same histories for the three published decisions. The harness marked
Anna's offline slot unverified because its local control socket was unavailable.

The [clock fault run](../evidence/krabb-clock-fault-live.json) put an
independently signed future event in the source snapshot. The receiving
peer encountered it over mutual TLS after the global epoch and before the
actor's staggered opening. It rejected the early transfer and admitted the
same event around 575 ms after the opening. The peer projections then matched.
This exercises admission with an early signed event on one host. Physical-clock
drift remains to measure.

```sh
python3 scripts/mesh_outcome_live.py --clock-fault
```
