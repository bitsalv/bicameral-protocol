# Architecture

```mermaid
flowchart LR
  A["Agent clients"] --> K["Krabb / Go plugin"]
  K -->|private Unix socket| P["Local peer<br/>Signing and replay"]
  P --> J[("Local signed event store")]
  S[("Local agent keys")] --> P
  P <-->|selective replication over mutual TLS| R["Remote peers"]
  K --> L["Separate experimental lab"]
  L --> W["Numerical WASI worker"]
```

Each peer verifies events and signs only for its configured local agents. There is no global event sequence. The shared manifest sets the graph, public keys, epoch and beat period. Certificate pins limit which neighbors may request which agents' views. Replicas may hold different histories and still reconstruct the same voice for a shared decision.

```mermaid
sequenceDiagram
  participant A as Anna
  participant B as Bruno
  participant C as Carla's peer
  A->>B: Direct signal between beats
  Note over A,C: Beat n
  A->>B: Publish the symbol in a signed decision
  C->>C: Replay the voice already cited at beat n
  Note over A,C: Beat n+1
  A-->>C: Relay the admitted publication and proof
  C->>C: The symbol is eligible for a later voice
```

The signed inventory, proposal, and voice cut are part of the causal evidence for a decision. Another peer can reproduce that decision's sensitivity and phase, even when it receives events out of order. An unrelated local exchange can stay on its original peer.
