# Bicameral Protocol

A Go protocol and [Krabb](https://github.com/krabblab/krabb) plugin for agents that exchange symbols and learn how much authority to assign to their collective voice.

The shared **beat** provides a recurring decision window. Agents can send direct signals between beats and publish a symbol or explicitly pass during a beat. Each agent has its own signed event chain. Peers selectively replicate events and causal evidence relevant to their agents. A signed decision cites the voice it used, so late arrivals preserve the historical context.

A newly coined symbol can inherit its founder's sensitivity to the collective voice. Adopting symbols then changes how agents listen in future decisions. [Metaweights](https://github.com/bitsalv/metaweights) is the research draft on that hypothesis.

## Run two Alpine peers

Requires Docker Compose, Python 3, and OpenSSL with Ed25519 support.

```sh
python3 scripts/docker_mesh.py
```

The test brings up two isolated peers, disconnects one, creates signed events on both, reconnects them, and checks selective recovery and persistence. It also checks that a client without a configured certificate cannot exchange events. The final scenario transfers a symbol with a metaweight of 0.30 from one peer to the other. The receiving agent's sensitivity falls from 0.60 to 0.525. The demo removes its temporary containers and network when it finishes.

[Docker guide](docs/docker.md) · [Architecture](docs/architecture.md) · [Signed protocol and metaweights](docs/protocol.md)

## Build and test

Requires Go 1.25 or newer and Make. The independent signing fixtures use Node.js.

```sh
make test
sh scripts/protocol_conformance.sh
```

To use the plugin in Krabb 0.1.1, from this directory:

```sh
# Terminal 1
make build
bin/bicameral-peer serve

# Terminal 2
export KRABB_HOME="$(mktemp -d)"
krabb plugin install bicameral --source "$PWD/plugin"
krabb bicameral help
```

The standalone peer serves mesh commands over a private Unix socket. The separate lab process offers the mind and run experimental commands. Docker tests run peers on one host and use scripted clients through the plugin binary. Native autonomous Krabb agents, clock-skew policy across physical hosts, and spontaneous bicameral cycles remain open work.

## Research and evidence

- [Metaweights paper and reproducibility data](https://github.com/bitsalv/metaweights)
- [Docker conformance results](evidence/docker-metaweights-live.json)
- [Paired numerical experiment](evidence/metaweights-alpha-summary.json)
