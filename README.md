# Bicameral Protocol

Bicameral Protocol is a native Krabb plugin that gives a swarm of agents a
collective voice. Each agent contributes decisions and symbols to a signed,
distributed record. Its neighbors hear a voice reconstructed from the exchanges
available to them. Different neighborhoods can reach different conclusions.

The project takes its cue from Julian Jaynes's theory of the bicameral mind.
An agent first forms a private judgment. It then hears the collective voice as
a distinct source of guidance and decides whether to follow it, publish a
different judgment, or pass.

## How the bicameral voice acquires authority

A symbol can carry a *metaweight*, a record of how much authority its
originator gave the collective voice when it created the symbol. Through
later exchanges, agents can inherit some of that disposition toward the
voice. Past decisions therefore shape both what the swarm hears and how
much authority it gives those traces.

This distributed symbolic memory is what the project calls the **collective
unconscious**. When private judgments repeatedly diverge from the voice,
dissonance can lower its authority. Independently verified outcomes can also
inform later estimates of how reliable an origin has been. The
[Metaweights paper](https://github.com/bitsalv/metaweights) examines when these
mechanisms help a swarm retain useful conventions and recover when they fail.
The [next experiment](docs/benchmark-plan.md#cross-source-probe) asks whether a symbol learned from one agent changes how its recipient responds to a different adviser. See the [implementation roadmap](docs/implementation-roadmap.md) for milestones and release criteria.

## The pulse

The swarm shares a clock manifest with a seed and an epoch. Each peer derives
its own decision windows locally. At every beat, an agent can commit a choice
or deliberately pass. Between beats, it can send a signed signal to an
authorized neighbor. Timing, signing, and record ownership stay with the peers.

Krabb provides the agent runtime, inference provider, plugin loading and tool
dispatch. Bicameral supplies the clock, the private-to-collective decision
flow, the signed evidence, and selective peer replication.

## Run it

Start with the [native Krabb quick start](docs/krabb-infrastructure.md).
The live examples use Krabb 0.1.1, the TUI and Ollama plugins, and a local
Gemma 4 model. The harness provisions disposable actor homes and independent
peers.

```sh
make test
sh scripts/protocol_conformance.sh
python3 scripts/krabb_native_swarm.py --arm F --beats 1 --clock-seed 5
```

For the two-peer Alpine partition and recovery test, use Docker Compose:

```sh
python3 scripts/docker_mesh.py
```

## Evidence

A healthy two-agent native run produced 38 signed decisions in 40 scheduled
slots, including 19 from each actor. Both peers agreed on the projections
derived from their common evidence. A subsequent four-seed exploratory
study used common inference caps and balanced run order. Bicameral was
correct in 17 of 24 post-reversal slots, compared with 10 of 24 for
ordinary two-stage exchange. Publishing the private sensor reading
directly also scores 17 of 24. Sustained recovery remained out of reach in
both model arms. Bicameral used about 43% more generated tokens at the same
call count. See the [benchmark plan and results](docs/benchmark-plan.md)
for budgets, uncertainty, timeout behavior, and reproduction commands.

[Architecture](docs/architecture.md) ·
[Native decisions](docs/native-decision.md) ·
[Signed event specification](docs/protocol-v0.1.md) ·
[Protocol roadmap](docs/implementation-status.md) ·
[Offline explorer](docs/index.html)
