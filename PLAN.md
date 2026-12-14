# Roadmap

The implementation has signed per-agent event chains, explicit voice cuts, selective replication, and a seeded beat with a separate direct-message path. The current conformance test moves a metaweight between two Alpine replicas over mutual TLS.

1. Test the network path across physical hosts under drift, bounded delays, and temporary partitions. Define an explicit clock-skew policy.
2. Connect native Krabb agents to voice and inbox tools and run their local policies without an operator initiating every turn.
3. Compare the effects of timing and inheritance with a factorial experiment. Measure useful task performance and convention recovery after environmental changes.
4. Evaluate spontaneous collective phase transitions separately from the demonstrated local transition rules.

The experimental laboratory remains separate from the peer protocol. The numerical alpha comparison can be reproduced with the alpha_summary.py script using the per-seed CSV in evidence.
