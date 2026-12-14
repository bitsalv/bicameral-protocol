"""Exercise a complete pulse using only the public Krabb protocol."""

import itertools
import json
import uuid

from mind_live import call


def main():
    name = "pulse-" + uuid.uuid4().hex[:12]
    call("create", name, "anna:bruno,bruno:carla,carla:anna,diego:elsa")
    sequence = itertools.count()
    ring = [("anna", "bruno"), ("bruno", "carla"), ("carla", "anna")]

    def say(a, b, symbol):
        return call("say", name, a, b, symbol, f"say-{next(sequence)}")["Symbol"]

    old = say("anna", "bruno", "new:north")
    say("bruno", "carla", old)
    alternate = say("anna", "bruno", "new:east")
    say("bruno", "carla", alternate)
    for _ in range(4):
        for a, b in ring:
            say(a, b, old)
    assert call("pulse", name, "anna")["Phase"] == "bicameral"
    for _ in range(3):
        for a, b in ring:
            request = f"dissent-{next(sequence)}"
            result = call("turn", name, a, b, alternate, old, request)
            assert result == call("turn", name, a, b, alternate, old, request)
    assert call("pulse", name, "anna")["Phase"] == "reflective"

    new = say("anna", "bruno", "new:east-path")
    say("bruno", "carla", new)
    for _ in range(6):
        for a, b in ring:
            say(a, b, new)
    for a, _ in ring:
        assert call("listen", name, a)["Signals"][0]["Symbol"]["ID"] == new
    for _ in range(3):
        for a, b in ring:
            call("turn", name, a, b, new, new, f"recover-{next(sequence)}")
    p = call("pulse", name, "anna")
    assert p["Phase"] == "bicameral" and p["Cycles"] == 1
    assert [t["To"] for t in p["Transitions"]] == [
        "dissonance", "reflective", "recomposition", "bicameral"
    ]
    isolated = call("pulse", name, "diego")
    assert isolated["Transitions"] == [] and isolated["Cycles"] == 0
    print(json.dumps(dict(Mind=name, Pulse=p, Isolated=isolated,
                          NewSymbol=new, Voice=call("listen", name, "anna")), indent=2))


if __name__ == "__main__":
    main()
