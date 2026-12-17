# Krabb as the agent infrastructure

Krabb provides the intelligence provider, native plugin discovery, tool policy, and agent-facing interfaces. Bicameral Protocol supplies the shared beat, the per-agent view of the voice, the symbol rules, and the decentralized signed record.

## Native plugin quick start

Use Krabb 0.1.1 with the TUI and Ollama plugins available in a dedicated
template home. Select the local Ollama provider and ensure it serves Gemma
4 on loopback. Set `KRABB` to the Krabb executable and `KRABB_HOME` to the
template home, then run these commands from the repository root:

```sh
make test
sh scripts/protocol_conformance.sh
python3 scripts/krabb_native_commit.py
python3 scripts/krabb_native_swarm.py --arm F --beats 1 --clock-seed 5
```

The live commands install the plugin into disposable homes. The swarm check
starts two independent actor schedulers and two peers with separate signing
keys and ledgers. Each actor derives the beat from the shared manifest and
enters Krabb through a native session. The scoped plugin records its private
judgment, reveals the collective voice, and commits the selected action.
The peer signs locally and selectively replicates eligible evidence.
For deployment policy and permission boundaries, see
[native decisions](native-decision.md) and the
[interoperability checklist](interop-checklist.md).

## One-shot provider baseline

- The Go plugin exposes operator commands and advertises the native Krabb tool capability. Its read-only bicameral_rules tool exposes the action contract. It requires the caller context supplied by Krabb.
- The autonomous client can select the rule-based policy or the Krabb model policy. The latter runs one bounded Krabb turn with the official Ollama provider and Gemma 4 on loopback. Only the local observation, voice weight, and a short list of permitted actions are sent to the model.
- The model selects A to follow its observation, B to adopt a known leading symbol from the voice, or C to pass. B is available only if supported by the agent's own inventory. The model cannot specify an actor, arbitrary symbol, cut, destination, or signing key. An invalid or timed-out result produces a pass if the beat is still open. The peer validates and signs the actual event.
- Tool discovery and invocation framing are tested separately from the autonomous selector. In the signed live test, the runner uses Krabb's one-shot provider interface. The model does not call the read-only rules tool during that turn. Scoped native tools for viewing and committing an agent's own turn and long-running Krabb agent sessions remain separate integration work.

## Live verification

Use a dedicated KRABB_HOME with the official Ollama plugin selected, a local Ollama server serving gemma4:latest, and the full path to Krabb in KRABB. Run:

```sh
make test
python3 scripts/krabb_llm_live.py
```

The check installs the plugin in the selected home, validates its advertised tool and caller-context checks through the JSON-RPC interface, and exercises a real signed decision. It does not use a remote model provider.

[Krabb documentation](https://krabb.sh/docs/) · [Krabb tool reference](https://krabb.sh/docs/tools/) · [Plugin development handbook](https://github.com/krabblab/krabb/blob/v0.1.1/krabb-handbook/plugins.md#tool-discovery-and-results) · [Live evidence](../evidence/krabb-llm-live.json)

## v0.15 baseline changes

Model choices preserve the signed inventory and carry no implicit metaweight proposal.
This applies to a deliberate pass as well as a timeout pass. A future explicit proposal
tool will need its own action contract.

The live model test now serializes the manifest and emitted event and calls
scripts/verify_event.mjs. This independent Node implementation rebuilds the event body,
checks its hash and Ed25519 signature, and binds its actor key to the manifest.
The test also changes the event label and requires rejection.
The check establishes cryptographic authenticity. Protocol conformance and replay
separately enforce causal and decision-slot validity.

The development branch contains the local v0.13 and v0.14 additions on top of
the published v0.12 baseline. The native session integration remains under development.

## Native host dispatch evidence

evidence/krabb-native-session.json records a real Krabb 0.1.1 daemon conversation
using the official TUI and Ollama plugins. The retained conversation contains
the model's bicameral_rules tool call and the returned rulebook.
scripts/krabb_native_live.py repeats that check against an already running
dedicated test daemon and inspects its saved conversation.

The test home needed a TUI owner policy allowing custom tools, a 32768-token
Ollama context override and inference.max_seconds=8000. With the original
restricted policy no tools were available. With a 4096-token context the host
rejected the turn before inference. The 8000-second value is an admission ceiling,
not measured inference duration or a suitable beat deadline. Pulse integration
must measure actual latency and use a smaller task-specific context.
The successful read-only invocation is a prerequisite for scoped view and commit
tools. Actor binding, commit idempotency and two-agent pulse tests remain open.
