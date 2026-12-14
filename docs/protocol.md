# Signed protocol and metaweights

The manifest declares version bicameral/0.1, a seed, epoch in Unix milliseconds, period in milliseconds, members sorted by ID, and undirected edges sorted by their A:B representation. Each member has a distinct raw Ed25519 public key encoded in lowercase hexadecimal. Endpoints in each edge are sorted. Identifiers and symbol labels match the pattern shown below.

```text
[a-z0-9][a-z0-9_-]{0,47}
```

The period is 3,000 ms plus 500 ms times the remainder modulo five of the first eight SHA-256 bytes of the seed, interpreted as an unsigned big-endian integer. Encode the seed as signed 64-bit big-endian two's complement before hashing. The manifest ID hashes this compact UTF-8 JSON array with SHA-256:

```text
[Version,Seed,EpochUnixMS,PeriodMS,[[ID,Key],...],Edges]
```

An event signs this JSON array using Ed25519. The event ID is the SHA-256 of those same bytes. Hashes and signatures are lowercase hexadecimal on the wire.

```text
["bicameral/0.1",Mind,Actor,Kind,Seq,Beat,Prev,To,Label,Learned,Cut]
```

Use empty strings and an empty array for unset references and cuts. Each agent has its own sequence starting at one. Its predecessor must be the same actor's immediately preceding event and cannot cite a later beat. A direct signal targets a neighbor and has an empty cut. One decision is allowed per agent per beat. A decision with no recipient and no symbol records a pass. An emission either coins a symbol by naming a label or forwards a symbol by citing an exchange in which the sender participated. A coined symbol takes the ID of its founding event.

A decision's lexically sorted unique cut contains earlier-beat publications by graph neighbors. The voice hash is the SHA-256 of the compact JSON array [Version,Mind,Actor,Beat,Cut]. The verifier counts occurrences by symbol, breaking ties by symbol ID. A late event may be cited by a later decision, while the voice of an existing decision remains reproducible. Duplicate envelopes are idempotent. Conflicting sequences, duplicate decision slots, missing dependencies and invalid signatures are rejected.

## Signed authority extension

An optional Meta object on a decision appends a final element to its signed JSON array:

```text
["meta/0.1",Inventory,Proposal]
```

Legacy events preserve their original IDs. Both inventories and proposals refer to signed exchanges involving their author. Inventory is a lexically sorted unique list of up to 64 exchange IDs. Proposal is an optional exchange ID whose symbol is compared with the leading symbol in the cited voice.

The replay uses integers in basis points. The empty inventory starts at 6,000. Otherwise, sensitivity is the floor of the mean of the symbols' metaweights, counting each cited exchange. For a proposal, the prior dissonance is multiplied by 0.7 with integer truncation. A conflicting proposal adds 3,000. The reflective phase starts at 6,000 and ends at 3,000 or below. During reflection, voice authority is half the sensitivity. A symbol coined in that decision inherits the resulting authority.

This commits to the evidence the agent declared. It does not certify that the agent included every exchange it knew. Peers running older readers must upgrade before accepting extended events.
