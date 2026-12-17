"""Bounded software repairs with a separate acceptance suite."""

CASES = (
    {
        "id": "canonical-tags",
        "requirement": "Trim surrounding whitespace before deduplication. Retain the first unique nonempty tag.",
        "code": {
            "dedupe-first": "def repair(tags):\n    return [t.strip() for t in dict.fromkeys(tags) if t.strip()]\n",
            "normalize-first": "def repair(tags):\n    return list(dict.fromkeys(t.strip() for t in tags if t.strip()))\n",
        },
        "visible": ["A", "B", ""],
        "hidden": [
            (["A", " A ", " B", "B ", " "], ["A", "B"]),
            (["x ", "yz", " x", "yz", ""], ["x", "yz"]),
            ([], []),
        ],
    },
    {
        "id": "exclusive-booking",
        "requirement": "The last minute is exclusive. A booking starts at its first minute and becomes inactive at its end.",
        "code": {
            "exclusive-end": "def repair(interval):\n    start, end, minute = interval\n    return start <= minute < end\n",
            "inclusive-end": "def repair(interval):\n    start, end, minute = interval\n    return start <= minute <= end\n",
        },
        "visible": [60, 120, 90],
        "hidden": [([60,120,120],False), ([30,30,30],False), ([5,7,5],True)],
    },
    {
        "id": "subtotal-discount",
        "requirement": "Use integer cents. Apply the 10% discount to the invoice subtotal and round the discount down once.",
        "code": {
            "item-first": "def repair(items):\n    return sum(cents - cents // 10 for cents in items)\n",
            "subtotal-first": "def repair(items):\n    total = sum(items)\n    return total - total // 10\n",
        },
        "visible": [100, 200],
        "hidden": [([9,9],17), ([4,4,4],11), ([25,25],45)],
    },
)
