# Container replication

Run the Docker test from the repository root:

```sh
python3 scripts/docker_mesh.py
```

The test uses an internal Docker network, separate data volumes, private configuration mounts, and no published host ports. Agent private keys remain on their assigned peer. Docker Compose can also provision persistent peers using BICAMERAL_DEMO_DIR, BICAMERAL_UID, and BICAMERAL_GID. Each service expects its own conf and data subdirectories.

The command below enables selective replication. Without the flag, the peer uses only the Unix control socket.

```sh
bicameral-peer serve --network /conf/network.json
```

The configuration specifies Listen, Mesh, Cert, Key, LocalActors, and Peers. Each peer entry has an HTTPS URL, the SHA-256 Fingerprint of the exact DER certificate, and a disjoint list of Actors. Distribute pins and the shared manifest through a trusted channel. Generate one certificate per replica. Keep TLS private keys separate from the Ed25519 agent seeds.

The requesting peer submits its event inventory. The server derives the allowed actor list from the authenticated certificate. It returns relevant events plus dependencies. The receiver verifies signatures, causal references, relevance, and the admitted beat before updating its store. Unrelated local events stay local. An event used as causal proof can be shared beyond the original recipient, so selective replication does not confer confidentiality.

Network configuration and identity membership are static. A causal proof must fit in one network batch, at most 64 events and approximately 64 KiB. Testing with independent host clocks and implementing certificate rotation are future work.
