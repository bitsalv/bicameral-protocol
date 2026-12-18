# Native Krabb turn pilot

The timing harness measures real `bicameral_rules` calls through Krabb 0.1.1 and the Ollama provider. It copies the configured test home into a temporary home and exposes a private trace descriptor to the plugin launcher. The trace contains the host session and turn plus tool timing. Published measurements use timing data and turn aliases. The harness stops the daemon it starts.

```sh
make test
sh scripts/protocol_conformance.sh
python3 scripts/krabb_turn_timing.py
BICAMERAL_TEST_CLOCK=slow python3 scripts/krabb_llm_live.py
```

Set `KRABB` to the Krabb executable and `KRABB_HOME` to a dedicated test home with the official Ollama and TUI plugins. The timing harness uses localhost Ollama, the dedicated TUI owner policy and a 32,768-token Ollama context. The first sample restarts Krabb but does not force the model out of Ollama memory. Parallel samples share the local provider. Time to tool invocation includes conversation admission and model inference. Plugin result time excludes host delivery and model continuation.

## Clock profiles

The default `bicameral/0.1` manifest derives periods of 3, 3.5, 4, 4.5 or 5 seconds from the seed. The opt-in `bicameral/0.1-slow` manifest multiplies that period by ten, yielding 30 to 50 seconds. Peers must agree on the profile, seed and epoch. The manifest version and period enter the signed mind identity. The event and voice encoding domains stay `bicameral/0.1`. Existing readers reject the opt-in profile when validating its manifest. This profile is a trial window for native model turns. Final timing should be calibrated on signed commits.

## Passing a short beat

A voluntary pass is an agent decision and can be signed while the slot is open.
A timeout pass is a local fallback. The reference runner aims to reserve 200 ms
for persistence, so the fallback is best effort. A closed slot is recorded as
missed. Report these three outcomes separately. Short beats remain a valid operating
mode. Evaluate them by the fraction of model decisions completed and the quality
of the resulting swarm behavior. The slow profile provides a comparison with
more time to deliberate.

## Binding native decisions

The same named TUI session reuses its host turn identifier across invocations in Krabb 0.1.1. A token indexed only by that identifier could survive beyond its intended request. The signed-write milestone should use a locally provisioned, single-use session per decision window unless a supported request-scoped identity is verified. Bind the session to the actor, peer, beat and deadline, and consume the grant and persist the event together. A retried commit may return the same event receipt. Concurrent and expired requests must be checked before supplying write tools.

This pilot measures read-only native tool calls. The signed slow-clock smoke test uses the existing one-shot model runner. A native listen-to-sign measurement requires the scoped commit tool. Queueing and generation are combined in the current measurements.

## Observed timings

The [five sampled turns](../evidence/krabb-native-turn-timing.json) all produced two valid tool invocations. Time to the second result at the plugin was 8.346–17.111 seconds. Median was 9.310 seconds. Final replies took 11.472–24.440 seconds. The two concurrent submissions took 11.103 and 17.111 seconds to the second tool. Tool handler time itself was 0.184–1.278 ms. The sample is too small to establish production tail latency. The original 3–5 second profiles cannot accommodate the sampled two-call path. The slow profile gives at least 12.889 seconds of margin above the largest observed two-tool time, before accounting for additional commit work.

The harness used two named test sessions on one Krabb daemon with one local Gemma 4 8B Q4_K_M provider. The repeated session preserved its identity after daemon restart. Its host turn value was also reused before and after restart. The other session had a different host context. The first run detected the reuse by failing the provisional uniqueness assertion. The final harness retains this condition as a measurement.

The test used the dedicated TUI owner policy that had previously allowed custom tool calls. The minimum policy for native writes, a model cold-start measurement, cancellation latency and a scoped native commit remain open. The first test of signed inference in a slow beat overlapped the native timing run and produced a signed fallback under the original 4.4-second model timeout. The slow smoke command now uses a separate 20-second inference budget, still bounded by the current slot.

The [signed slow-clock run](../evidence/krabb-slow-clock-live.json) subsequently used a 50-second period and recorded a model decision in beat 1. The independent Node verifier accepted the public fixture and rejected the altered event. Go replay also accepted the signed fixture. This checks the new manifest and signing path with actual inference. It gives no direct measurement of native tool commit latency.

The [standard-profile Docker regression](../evidence/krabb-clock-standard-docker.json)
recorded ten signed rule-based decisions across two Alpine peers, with consistent
replay on both peers.

## Caller timeout and provider cancellation

A disposable Krabb 0.1.1 daemon opened a chat request against a controlled
loopback provider. The provider held its response open until explicitly
released. Killing the TUI caller took about 4 ms. Its provider connection
remained open throughout the four-second observation window. Once the fixture
released the request, a fresh native TUI session completed a follow-up turn.
The probe isolates cancellation propagation and uses no model inference.
Record a TUI timeout as an expired slot and continue treating provider
cancellation as an independent runtime property.

Reproduce with `python3 scripts/krabb_stalled_provider.py` and the same
`KRABB` and `KRABB_HOME` settings used for the timing pilot. See the
[sanitized result](../evidence/krabb-stalled-provider-live.json).

## Cold and warm provider samples

An idle loopback Ollama provider reported an empty model inventory before a
disposable Krabb daemon sent the first short chat. With Gemma 4 and a
32,768-token context setting, the first reply took 16.27 seconds including
6.89 seconds of provider-reported load time. The identical prompt in a new
session with the model resident took 1.33 seconds. This is one sample per
phase. The warm sample can benefit from provider-side prompt caching. These
are conversational latencies measured independently of commit deadlines.
The separate Ollama process attempted for this probe could not start its
model runner on the test host. The successful probe used the already
running provider after it became idle.

Use `python3 scripts/krabb_cold_provider.py --idle-provider-port 11434`
while the local provider has no loaded models. The command leaves the
provider running. See the [provider counters](../evidence/krabb-cold-provider-live.json).

The metered [software feasibility run](../evidence/krabb-native-software-repair/native-decisions.json)
also observes late terminal responses with real local inference. During its
second beat, an outstanding request for each actor completed 2.191 and
8.194 seconds after the slot deadline. Both corresponding TUI calls recorded
a timeout. The time deltas use the signed-slot deadline as the reference.
Provider accounting for unfinished streams on the final beat is incomplete.
