"""A bounded local model client of Bicameral Protocol. No model tools are enabled."""
import json
import urllib.request
import uuid

from mind_live import call


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def main():
    name = "model-" + uuid.uuid4().hex[:12]
    call("create", name, "anna:bruno,carla:bruno")
    wet = call("say", name, "anna", "bruno", "new:wet", "wet")
    call("say", name, "anna", "bruno", wet["Symbol"], "repeat")
    dry = call("say", name, "carla", "bruno", "new:dry", "dry")
    voice = call("listen", name, "bruno")
    inbox = call("hear", name, "bruno")
    assert len(inbox) == 3 and voice["Signals"][0]["Symbol"]["ID"] == wet["Symbol"]
    top = voice["Signals"][0]
    names = {r["Symbol"]: r["Input"][4:] for r in inbox if r["Input"].startswith("new:")}
    prompt = (
        "Your observation: a surface has no water. "
        f"Neighborhood voice: {top['Symbol']['Label']} "
        f"(relative score {top['Score']:.2f}). "
        "Propose a symbol based on your observation. "
        f"A means {names[wet['Symbol']]}. B means {names[dry['Symbol']]}. "
        "Output A or B only."
    )
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
    endpoint = "http://127.0.0.1:11434/api"
    with opener.open(endpoint + "/tags", timeout=5) as response:
        models = json.load(response)["models"]
    local = next(m for m in models if m["name"] == "gemma4:latest"
                 and m["size"] > 1048576 and not m.get("remote_host")
                 and m["details"]["format"] == "gguf")
    request = urllib.request.Request(
        endpoint + "/generate", headers={"Content-Type": "application/json"},
        data=json.dumps(dict(model=local["name"], prompt=prompt, stream=False, think=False,
                             options=dict(num_ctx=512, num_predict=1, temperature=0))).encode(),
    )
    with opener.open(request, timeout=90) as response:
        result = json.load(response)
    answer = result["response"].strip()
    if not result["done"] or result["eval_count"] != 1 or answer not in ("A", "B"):
        raise ValueError("Invalid one-token model response")
    selected = {"A": wet, "B": dry}[answer]["Symbol"]
    reflection = call("reflect", name, "bruno", selected, "model-proposal")
    turn = call("say", name, "bruno", "carla", selected, "model-emission")
    after = call("listen", name, "bruno")
    assert turn["Symbol"] == selected
    print(json.dumps(dict(Mind=name, Model=local["name"], Digest=local["digest"],
                          Before=voice, Response=answer, Reflection=reflection,
                          Message=turn, After=after, Prompt=prompt), indent=2))


if __name__ == "__main__":
    main()
