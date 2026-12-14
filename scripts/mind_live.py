"""Live smoke test for the persistent bicameral protocol through Krabb."""

import json
import os
import subprocess
import uuid


def call(*args, fail=False):
    krabb = os.environ.get("KRABB", "krabb")
    result = subprocess.run(
        [krabb, "bicameral", "mind", *args], capture_output=True, text=True, timeout=10
    )
    if fail:
        assert result.returncode != 0, args
        return None
    assert result.returncode == 0, result.stderr
    return json.loads(result.stdout)


def main():
    name = "mind-" + uuid.uuid4().hex[:12]
    call("create", name, "anna:bruno,bruno:carla,diego:elsa")
    first = call("say", name, "anna", "bruno", "new:north", "a1")
    assert call("say", name, "anna", "bruno", "new:north", "a1") == first
    call("say", name, "anna", "bruno", "new:south", "a1", fail=True)
    call("say", name, "anna", "carla", first["Symbol"], "blocked", fail=True)
    assert call("hear", name, "bruno") == [first]
    assert call("hear", name, "carla") == []
    assert call("listen", name, "diego")["Signals"] == []

    alternate = call("say", name, "bruno", "carla", "new:south", "b1")
    for n in range(3):
        call("reflect", name, "bruno", alternate["Symbol"], f"dissent-{n}")
    reflective = call("listen", name, "bruno")
    assert reflective["Phase"] == "reflective" and reflective["VoiceWeight"] == 0.3
    echo = call("say", name, "bruno", "carla", "new:south-path", "b2")
    carla = call("listen", name, "carla")
    assert carla["Signals"][0]["Symbol"]["ID"] == echo["Symbol"]
    assert carla["Signals"][0]["Symbol"]["Metaweight"] == reflective["VoiceWeight"]
    assert carla["Sensitivity"] < 0.6
    for n in range(3):
        call("reflect", name, "bruno", first["Symbol"], f"align-{n}")
    recomposed = call("listen", name, "bruno")
    assert recomposed["Phase"] == "bicameral"
    print(json.dumps({"Mind": name, "First": first, "Reflective": reflective,
                      "Receiver": carla, "Recomposed": recomposed}, indent=2))


if __name__ == "__main__":
    main()
