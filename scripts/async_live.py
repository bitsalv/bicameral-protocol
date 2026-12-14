"""Verify direct and collective decisions through the installed Krabb plugin."""

import json
import uuid

from mind_live import call


def main():
    name = "async-" + uuid.uuid4().hex[:12]
    call("create", name, "anna:bruno,anna:carla", "42")
    private = call("signal", name, "anna", "bruno", "new:east", "direct-1")
    assert private == call("signal", name, "anna", "bruno", "new:east", "direct-1")
    assert call("hear", name, "bruno") == [private]
    assert call("hear", name, "carla") == []
    assert call("listen", name, "carla")["Signals"] == []
    assert not call("beat", name, "anna")["Decided"]

    # A busy runner may cross an epoch boundary between reading and committing.
    for _ in range(3):
        n = str(call("beat", name, "anna")["Number"])
        try:
            published = call("decide", name, "anna", n, "publish", "emit",
                             "bruno", "-", private["Symbol"])
            break
        except AssertionError as error:
            if "beat closed or not open" not in str(error):
                raise
    else:
        raise AssertionError("Could not publish within an open beat")
    before = call("listen", name, "carla")
    assert before["Signals"][0]["Symbol"]["ID"] == private["Symbol"]
    direct = call("signal", name, "anna", "bruno", "new:west", "direct-2")
    after = call("listen", name, "carla")
    assert before["Signals"] == after["Signals"]
    assert call("hear", name, "bruno") == [private, published, direct]
    assert call("hear", name, "carla") == []
    call("signal", name, "bruno", "carla", private["Symbol"], "non-neighbor", fail=True)
    print(json.dumps(dict(Mind=name, FirstDirect=private, Published=published,
                          SecondDirect=direct, VoiceBefore=before, VoiceAfter=after), indent=2))


if __name__ == "__main__":
    main()
