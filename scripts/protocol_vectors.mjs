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
  Version: version, Seed: 42, EpochUnixMS: Number(process.env.BICAMERAL_VECTOR_EPOCH_MS ?? 1_800_000_000_000), PeriodMS: 4500,
  Members: actors.map((ID) => ({
    ID, Key: createPublicKey(keys.get(ID)).export({ format: "der", type: "spki" }).subarray(-32).toString("hex"),
  })),
  Edges: [["anna", "bruno"], ["anna", "carla"], ["carla", "dario"]],
};
function mindID(manifest) {
  const values = [manifest.Version, manifest.Seed, manifest.EpochUnixMS, manifest.PeriodMS,
    manifest.Members.map(({ ID, Key }) => [ID, Key]), manifest.Edges];
  if (manifest.VoicePolicy || manifest.EvaluatorKey) values.push(manifest.VoicePolicy || "");
  if (manifest.EvaluatorKey) values.push(manifest.EvaluatorKey);
  return hash(bytes(values));
}
const Mind = mindID(Manifest);

function event({ Actor, Kind, Seq, Beat, Prev = "", To = "", Label = "", Learned = "", Cut = [], Meta, Outcome }, mind = Mind) {
  const fields = [version, mind, Actor, Kind, Seq, Beat, Prev, To, Label, Learned, Cut];
  if (Meta) fields.push(["meta/0.1", Meta.Inventory, Meta.Proposal]);
  if (Outcome) {
    const { Decision, Task, Attestation: a } = Outcome;
    fields.push(["outcome-evidence/0.1", Decision, Task, a.Action, a.Label,
                 a.ConfidenceBP, a.MeasuredUnixMS, a.Signature]);
  }
  const body = bytes(fields);
  return {
    Mind: mind, Actor, Kind, Seq, Beat, Prev, To, Label, Learned, Cut,
    ...(Meta ? { Meta } : {}),
    ...(Outcome ? { Outcome } : {}),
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
const agreement = [];
for (let n = 0; n < 3; n++) {
  const vote = event({
    Actor: "carla", Kind: "decision", Seq: 7 + n, Beat: 7 + n, Prev: previous,
    Cut: [late.ID], Meta: { Inventory: [late.ID], Proposal: late.ID },
  });
  agreement.push(vote);
  previous = vote.ID;
}

const adopt = event({
  Actor: "anna", Kind: "decision", Seq: 3, Beat: 7, Prev: published.ID, Cut: [sprout.ID],
  Meta: { Inventory: [signal.ID, published.ID, sprout.ID].sort(), Proposal: "" },
});
const base = [signal, before, published, after];
const status = {
  Signal: signal.ID, Before: before.ID, Published: published.ID, After: after.ID,
  Late: late.ID, Newer: newer.ID, Sprout: sprout.ID, Adopt: adopt.ID,
  Dissent: dissent.map(vote => vote.ID), Agreement: agreement.map(vote => vote.ID),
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
  "meta-recovery": [...base, late, newer, ...dissent, adopt, ...agreement].reverse(),
  tampered: [{ ...signal, Label: "south" }, ...base.slice(1)],
  missing: base.slice(1),
  conflict: [...base, late, conflict],
  "private-cut": [signal, privateCut],
  "future-cut": [signal, published, futureCut],
})) write(name, { Manifest, Events });


for (const [name, profile, policy] of [
  ["clock-slow", "bicameral/0.1-slow"],
  ["clock-staggered", "bicameral/0.1-staggered"],
  ["clock-segmented", "bicameral/0.1-segmented"],
  ["voice-recent", "bicameral/0.1-segmented", "recent"],
  ["voice-origin", "bicameral/0.1-segmented", "origin"],
]) {
  const manifest = { ...Manifest, Version: profile, PeriodMS: Manifest.PeriodMS * 10 };
  if (policy) manifest.VoicePolicy = policy;
  const signed = event({ Actor: "anna", Kind: "decision", Seq: 1, Beat: 0,
    To: "bruno", Label: "east" }, mindID(manifest));
  write(name, { Manifest: manifest, Events: [signed] });
  if (name === "clock-staggered") {
    const future = event({Actor:"bruno", Kind:"decision", Seq:1, Beat:0,
                          To:"anna", Label:"west"}, mindID(manifest));
    write("clock-staggered-delayed-event", {Manifest: manifest, Events: [future]});
  }
}


const evaluator = createPrivateKey({
  key: Buffer.from("302e020100300506032b657004220420" + hash(Buffer.from("public-conformance-evaluator")), "hex"),
  format: "der", type: "pkcs8",
});
const calibrationManifest = { ...Manifest, Version: "bicameral/0.1-segmented",
  PeriodMS: Manifest.PeriodMS * 10,
  EvaluatorKey: createPublicKey(evaluator).export({format:"der",type:"spki"}).subarray(-32).toString("hex"),
};
const calibrationMind = mindID(calibrationManifest);
const emitted = event({ Actor:"bruno", Kind:"decision", Seq:1, Beat:0, To:"anna", Label:"west" }, calibrationMind);
const dependent = event({ Actor:"anna", Kind:"decision", Seq:1, Beat:1, Cut:[emitted.ID] }, calibrationMind);
const task = hash(Buffer.from("fixture-task"));
const attestation = { Action: dependent.ID+":"+task, Label:"east", ConfidenceBP:10000,
                      MeasuredUnixMS:calibrationManifest.EpochUnixMS + calibrationManifest.PeriodMS };
attestation.Signature = sign(null, bytes(["sensor-outcome/0.1", attestation.Action, attestation.Label,
  attestation.ConfidenceBP, attestation.MeasuredUnixMS]), evaluator).toString("hex");
const outcome = { Decision:dependent.ID, Task:task, Attestation:attestation };
const calibrated = event({ Actor:"anna", Kind:"decision", Seq:2, Beat:2, Prev:dependent.ID,
  To:"bruno", Label:"east", Outcome:outcome }, calibrationMind);
const invalidOutcome = event({ Actor:"anna", Kind:"decision", Seq:2, Beat:2, Prev:dependent.ID,
  Outcome:{...outcome, Attestation:{...attestation, Label:"west"}} }, calibrationMind);
const duplicateOutcome = event({ Actor:"anna", Kind:"decision", Seq:3, Beat:3, Prev:calibrated.ID,
  Outcome:outcome }, calibrationMind);
write("calibration", {Manifest:calibrationManifest,Events:[calibrated,dependent,emitted]});
write("calibration-invalid", {Manifest:calibrationManifest,Events:[invalidOutcome,emitted,dependent]});
write("calibration-duplicate", {Manifest:calibrationManifest,Events:[duplicateOutcome,calibrated,dependent,emitted]});

const otherOrigin = event({Actor:"carla", Kind:"decision", Seq:1, Beat:2,
                           To:"anna", Label:"east"}, calibrationMind);
const secondAudit = event({Actor:"anna", Kind:"decision", Seq:3, Beat:3,
                           Prev:calibrated.ID, Cut:[otherOrigin.ID]}, calibrationMind);
const secondTask = hash(Buffer.from("fixture-source-task"));
const positive = {Action: secondAudit.ID+":"+secondTask, Label:"east", ConfidenceBP:10000,
                  MeasuredUnixMS:calibrationManifest.EpochUnixMS + 3*calibrationManifest.PeriodMS};
positive.Signature = sign(null, bytes(["sensor-outcome/0.1", positive.Action, positive.Label,
    positive.ConfidenceBP, positive.MeasuredUnixMS]), evaluator).toString("hex");
const secondCalibration = event({Actor:"anna", Kind:"decision", Seq:4, Beat:4,
    Prev:secondAudit.ID, To:"bruno", Label:"east",
    Outcome:{Decision:secondAudit.ID, Task:secondTask, Attestation:positive}}, calibrationMind);
write("calibration-sources", {Manifest:calibrationManifest,
    Events:[secondCalibration,otherOrigin,calibrated,emitted,secondAudit,dependent]});

const wideManifest = { ...Manifest, Version: "bicameral/0.1-segmented", PeriodMS: Manifest.PeriodMS * 10 };
const wideMind = mindID(wideManifest);
const wideEvents = [];
for (let n = 0; n < 65; n++) {
  wideEvents.push(event({ Actor: "anna", Kind: "signal", Seq: n + 1, Beat: 0,
    Prev: wideEvents.at(-1)?.ID ?? "", To: "carla", Label: "east" }, wideMind));
}
wideEvents.push(event({ Actor: "anna", Kind: "decision", Seq: 66, Beat: 1,
  Prev: wideEvents.at(-1).ID, To: "bruno", Label: "east" }, wideMind));
write("wide-proof", { Manifest: wideManifest, Events: wideEvents });

const replacement = createPrivateKey({
  key: Buffer.from("302e020100300506032b657004220420" + hash(Buffer.from("public-conformance-replacement")), "hex"),
  format: "der", type: "pkcs8",
});
const successorKey = createPublicKey(replacement).export({format:"der",type:"spki"}).subarray(-32).toString("hex");
const successor = { ...Manifest, EpochUnixMS: Manifest.EpochUnixMS + Manifest.PeriodMS,
  Members: Manifest.Members.map(member => member.ID === "anna" ? { ...member, Key: successorKey } : member),
};
const rotation = {Previous:Manifest,Successor:successor,Actor:"anna"};
rotation.PreviousSignature = sign(null, bytes(["key-rotation/0.1",Mind,mindID(successor),"anna","previous"]),
  keys.get("anna")).toString("hex");
rotation.SuccessorSignature = sign(null, bytes(["key-rotation/0.1",Mind,mindID(successor),"anna","successor"]),
  replacement).toString("hex");
write("rotation",rotation);
write("rotation-invalid",{...rotation,SuccessorSignature:rotation.PreviousSignature});

// A quorum of previous actors approves replacing Dario with Elena.
// Elena proves possession of her new signing key, under an independent role.
const joiner = createPrivateKey({
  key: Buffer.from("302e020100300506032b657004220420" + hash(Buffer.from("public-conformance-key:elena")), "hex"),
  format: "der", type: "pkcs8",
});
const membershipSuccessor = {
  ...Manifest,
  EpochUnixMS: Manifest.EpochUnixMS + Manifest.PeriodMS,
  Members: [...Manifest.Members.slice(0, 3), {
    ID: "elena", Key: createPublicKey(joiner).export({format:"der", type:"spki"}).subarray(-32).toString("hex"),
  }],
  Edges: [["anna", "bruno"], ["anna", "carla"], ["carla", "elena"]],
};
const membershipSignature = (Actor, role, key) => {
  const body = bytes(["membership-transition/0.1", Mind, mindID(membershipSuccessor), Actor, role]);
  return {Actor, Signature: sign(null, body, key).toString("hex")};
};
const membership = {
  Previous: Manifest,
  Successor: membershipSuccessor,
  Approvals: actors.slice(0, 3).map(actor => membershipSignature(actor, "approve", keys.get(actor))),
  Admissions: [membershipSignature("elena", "admit", joiner)],
};
write("membership", membership);
write("membership-underquorum", {...membership, Approvals: membership.Approvals.slice(0, 2)});
write("membership-without-admission", {...membership, Admissions: []});
write("membership-duplicate-approval", {...membership, Approvals: [
  membership.Approvals[0], membership.Approvals[0], membership.Approvals[1],
]});
