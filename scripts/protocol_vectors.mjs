// Independent Node implementation of the documented signing format.
// Fixture keys are public derivatives of short labels. Use only in tests.
import { createHash, createPrivateKey, createPublicKey, sign } from "node:crypto";
import { mkdirSync, writeFileSync } from "node:fs";

const version = "bicameral/0.1";
const hash = (bytes) => createHash("sha256").update(bytes).digest("hex");
const bytes = (value) => Buffer.from(JSON.stringify(value), "utf8");
const actors = ["anna", "bruno", "carla", "dario"];
const keys = new Map(actors.map((name) => {
  const seed = hash(Buffer.from("public-conformance-key:" + name));
  const key = createPrivateKey({
    key: Buffer.from("302e020100300506032b657004220420" + seed, "hex"),
    format: "der", type: "pkcs8",
  });
  return [name, key];
}));

const Manifest = {
  Version: version, Seed: 42, EpochUnixMS: 1_800_000_000_000, PeriodMS: 4500,
  Members: actors.map((ID) => ({
    ID, Key: createPublicKey(keys.get(ID)).export({ format: "der", type: "spki" }).subarray(-32).toString("hex"),
  })),
  Edges: [["anna", "bruno"], ["anna", "carla"], ["carla", "dario"]],
};
const Mind = hash(bytes([
  Manifest.Version, Manifest.Seed, Manifest.EpochUnixMS, Manifest.PeriodMS,
  Manifest.Members.map(({ ID, Key }) => [ID, Key]), Manifest.Edges,
]));

function event({ Actor, Kind, Seq, Beat, Prev = "", To = "", Label = "", Learned = "", Cut = [], Meta }) {
  const fields = [version, Mind, Actor, Kind, Seq, Beat, Prev, To, Label, Learned, Cut];
  if (Meta) fields.push(["meta/0.1", Meta.Inventory, Meta.Proposal]);
  const body = bytes(fields);
  return {
    Mind, Actor, Kind, Seq, Beat, Prev, To, Label, Learned, Cut,
    ...(Meta ? { Meta } : {}),
    ID: hash(body), Signature: sign(null, body, keys.get(Actor)).toString("hex"),
  };
}

const signal = event({ Actor: "anna", Kind: "signal", Seq: 1, Beat: 0, To: "bruno", Label: "east" });
const before = event({ Actor: "carla", Kind: "decision", Seq: 1, Beat: 1 });
const published = event({
  Actor: "anna", Kind: "decision", Seq: 2, Beat: 1, Prev: signal.ID, To: "bruno", Learned: signal.ID,
});
const after = event({
  Actor: "carla", Kind: "decision", Seq: 2, Beat: 2, Prev: before.ID, Cut: [published.ID],
});
const late = event({
  Actor: "dario", Kind: "decision", Seq: 1, Beat: 1, To: "carla", Label: "west",
});
const newer = event({
  Actor: "carla", Kind: "decision", Seq: 3, Beat: 3, Prev: after.ID,
  Cut: [published.ID, late.ID].sort(),
});
const conflict = event({
  Actor: "anna", Kind: "decision", Seq: 3, Beat: 1, Prev: published.ID,
});
const privateCut = event({
  Actor: "carla", Kind: "decision", Seq: 1, Beat: 1, Cut: [signal.ID],
});
const futureCut = event({
  Actor: "carla", Kind: "decision", Seq: 1, Beat: 1, Cut: [published.ID],
});
const dissent = [];
let previous = newer.ID;
for (let n = 0; n < 3; n++) {
  const vote = event({
    Actor: "carla", Kind: "decision", Seq: 4 + n, Beat: 4 + n, Prev: previous,
    Cut: [published.ID], Meta: { Inventory: [late.ID], Proposal: late.ID },
    ...(n === 2 ? { To: "anna", Label: "west-path" } : {}),
  });
  dissent.push(vote);
  previous = vote.ID;
}
const sprout = dissent[2];
const adopt = event({
  Actor: "anna", Kind: "decision", Seq: 3, Beat: 7, Prev: published.ID, Cut: [sprout.ID],
  Meta: { Inventory: [signal.ID, published.ID, sprout.ID].sort(), Proposal: "" },
});
const base = [signal, before, published, after];
const status = {
  Signal: signal.ID, Before: before.ID, Published: published.ID, After: after.ID,
  Late: late.ID, Newer: newer.ID, Sprout: sprout.ID, Adopt: adopt.ID,
};
const dir = process.argv[2] ?? "protocol/testdata";
mkdirSync(dir, { recursive: true });
function write(name, value) {
  writeFileSync(dir + "/" + name + ".json", JSON.stringify(value, null, 2) + "\n");
}
write("ids", status);
for (const [name, Events] of Object.entries({
  base, reordered: [after, published, before, signal, published, signal],
  late: [...base, late, newer],
  meta: [...base, late, newer, ...dissent, adopt].reverse(),
  tampered: [{ ...signal, Label: "south" }, ...base.slice(1)],
  missing: base.slice(1),
  conflict: [...base, late, conflict],
  "private-cut": [signal, privateCut],
  "future-cut": [signal, published, futureCut],
})) write(name, { Manifest, Events });
