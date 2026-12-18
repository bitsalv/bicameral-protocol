# Bicameral Protocol architecture

## Native Krabb agents and local peers

A shared manifest commits to the participants, public keys, clock seed, epoch
and topology. Each actor derives the pulse from its local clock. Krabb owns
the session, the model call and plugin dispatch. Its local Bicameral peer
owns the signing key and journal, applies the protocol rules and serves the
actor's view. Every peer can continue with the evidence it already holds.

```mermaid
flowchart LR
    M["Shared manifest<br/>Seed, epoch, graph and public keys"]
    subgraph A["Peer A deployment"]
        AS["Anna's local scheduler"] --> AK["Krabb session and model"]
        AK --> AP["Native Bicameral plugin"]
        AP --> AR["Peer A<br/>Validate, sign and replay"]
        AR --> AJ[("Anna's local signed journal")]
    end
    subgraph B["Peer B deployment"]
        BS["Bruno's local scheduler"] --> BK["Krabb session and model"]
        BK --> BP["Native Bicameral plugin"]
        BP --> BR["Peer B<br/>Validate, sign and replay"]
        BR --> BJ[("Bruno's local signed journal")]
    end
    M --> AS
    M --> BS
    M --> AR
    M --> BR
    AR <-->|"Signed events and required proofs over mutual TLS"| BR
```

The owner provisions actor grants and evaluator rights through the private
operator socket. A native plugin can use a separate restricted socket.
The peer verifies the grant, turn, slot, actor head and evidence before
signing. The [deployment and compatibility checklist](interop-checklist.md)
describes the identities and local privileges.

## A decision at the pulse

```mermaid
sequenceDiagram
    participant S as Local actor scheduler
    participant K as Krabb model session
    participant P as Native plugin
    participant R as Actor's signing peer
    participant N as Neighbor peer

    Note over S,R: The local clock opens beat n
    S->>R: Provision one actor and observation for this slot
    S->>K: Start native deliberation
    K->>P: Submit private judgment
    P->>R: Record judgment and freeze the signed evidence cut
    R-->>K: Current voice, bounded choices and view token
    K->>R: Commit selected action through the plugin
    R-->>K: Signed publication or pass receipt
    R-->>N: Share eligible signed evidence and its dependencies

    Note over K,N: A granted direct signal can be sent between pulses
    Note over R,N: Earlier cited cuts remain unchanged
```

A direct signal first becomes evidence for its intended recipient. A later
published decision can make the symbol available to other eligible peers.
Each decision cites a cut, the exact set of exchanges it used. A peer can
reconstruct a historical voice from the event and those dependencies even
if its current store contains newer evidence. Distinct neighborhoods can
hear distinct voices.

A symbol can carry the voice sensitivity that shaped its publication.
Private judgments contribute to dissonance when they cite eligible evidence.
Sustained disagreement may reduce the influence of the voice for that
actor. This makes reflection a property of the evidence and local actor
history. The shared pulse provides the opportunity to participate.

## Verification and recovery

```mermaid
flowchart LR
    D["Signed decision with a staged local task"] --> E["Authorized independent evaluator"]
    E --> O["Signed outcome and durable local receipt"]
    O --> P["Peer verifies the evaluator and original decision"]
    P --> F["A later native decision can cite the result"]
    F --> R["Every eligible peer can replay the signed evidence"]
```

During a partition, each peer signs only for its configured local actors and
keeps its own history. On reconnect the peers request eligible evidence and
its proof dependencies over mutually authenticated TLS. A receiving peer
rejects an early event. Sharing retries can admit it once its actor's beat opens. Peers agree on the
projection of the same accepted evidence cut while retaining the records
relevant to their own neighborhoods.

Offline checkpoints bind a complete stopped peer journal, actor heads and
native grant records for recovery. Experimental rotation and membership
proofs link a successor epoch to the approved previous manifest. Peers
provision the successor locally and historical records retain the identity
of their own journal.

The repository also includes a numerical research laboratory with its own
worker and supervisor. That process runs the numerical experiments.
The native swarm, its pulse and signed peer replication run through Krabb
and the peer processes shown above.

[Signed event specification](protocol-v0.1.md) ·
[Native decisions](native-decision.md) ·
[Verification and retention](verification-and-retention.md) ·
[Benchmark evidence](benchmark-plan.md)
