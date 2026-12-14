"""Reconstruct local associations and directed weights independently of Go."""
import json
import math
import subprocess
import sys
from pathlib import Path


def check(path):
    receipt = json.loads(subprocess.check_output(["bin/lab", "check", path]))
    records = [json.loads(line) for line in Path(path).read_text().splitlines()]
    if receipt["Status"] != "completed":
        return False
    cfg = records[0]["Data"]["config"]
    graph = records[-2]["Data"]
    neighbors = graph["Neighbors"]
    trust = [[float(j in row) for j in range(12)] for row in neighbors]
    lex = [[{}, {}] for _ in neighbors]
    last = [""] * 12
    symbols = set()
    events = [r["Data"] for r in records if r["Kind"] == "event"]
    assert len(events) == cfg["Steps"] == receipt["Steps"]
    for t, e in enumerate(events, 1):
        i,j,m,h,s = e["Speaker"],e["Listener"],e["Seen"],e["HeardContext"],str(e["Symbol"])
        assert j in neighbors[i] and t == e["T"]
        assert e["Parents"] == [last[i],last[j]]
        last[i] = last[j] = e["Hash"]
        if e["Invented"]:
            assert not lex[i][m] and s == str(t) and s not in symbols
            symbols.add(s)
        assert s in symbols
        a,b = lex[j][h].get(s,0),lex[j][1-h].get(s,0)
        w = trust[j][i]
        assert math.isclose(w,float(e["Before"]))
        trust[j][i] += cfg["Rate"] * (1+.9*(a-b)/(a+b+2)-w)
        assert math.isclose(trust[j][i],float(e["After"]))
        for agent,context in ((i,m),(j,h)):
            row = lex[agent][context]
            row[s] = row.get(s,0)+1
    assert lex == [a["Lex"] for a in graph["Agents"]]
    assert symbols == set(graph["Symbols"])
    for row,expected in zip(trust,graph["Trust"]):
        assert all(math.isclose(a,b) for a,b in zip(row,expected))
    return True


if __name__ == "__main__":
    print("Reconstructed", sum(check(p) for p in sys.argv[1:]), "complete graphs")
