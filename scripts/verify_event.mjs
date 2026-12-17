import { createHash, createPublicKey, verify } from "node:crypto";
import { readFileSync } from "node:fs";

const { Manifest: m, Event: e } = JSON.parse(readFileSync(process.argv[2], "utf8"));
const bytes = value => Buffer.from(JSON.stringify(value), "utf8");
const hash = value => createHash("sha256").update(bytes(value)).digest("hex");
const eventDomain = "bicameral/0.1";
const speed = new Map([[eventDomain, 1], ["bicameral/0.1-slow", 10], ["bicameral/0.1-segmented", 10], ["bicameral/0.1-staggered", 10]]).get(m.Version);
if (!speed) throw new Error("unsupported manifest");
if (!Number.isSafeInteger(m.Seed)) throw new Error("invalid seed");
const seed = Buffer.alloc(8);
seed.writeBigInt64BE(BigInt(m.Seed));
const bucket = createHash("sha256").update(seed).digest().readBigUInt64BE() % 5n;
if (m.PeriodMS !== speed * (3000 + 500 * Number(bucket))) throw new Error("invalid period");
const manifestFields = [m.Version, m.Seed, m.EpochUnixMS, m.PeriodMS,
  m.Members.map(({ID, Key}) => [ID, Key]), m.Edges];
if (m.VoicePolicy) {
  if (m.Version !== "bicameral/0.1-segmented" || !["recent","origin"].includes(m.VoicePolicy)) {
    throw new Error("invalid voice policy");
  }
}
if (m.EvaluatorKey && (m.Version !== "bicameral/0.1-segmented" ||
                       !/^[a-f0-9]{64}$/.test(m.EvaluatorKey))) throw new Error("invalid evaluator key");
if (m.VoicePolicy || m.EvaluatorKey) manifestFields.push(m.VoicePolicy || "");
if (m.EvaluatorKey) manifestFields.push(m.EvaluatorKey);
const mind = hash(manifestFields);
const members = m.Members.filter(member => member.ID === e.Actor);
if (members.length !== 1 || mind !== e.Mind) throw new Error("unknown actor or manifest");
const fields = [eventDomain, e.Mind, e.Actor, e.Kind, e.Seq, e.Beat,
  e.Prev, e.To, e.Label, e.Learned, e.Cut ?? []];
if (e.Meta) fields.push(["meta/0.1", e.Meta.Inventory ?? [], e.Meta.Proposal]);
if (e.Outcome) {
  const {Decision,Task,Attestation:a}=e.Outcome;
  if (!m.EvaluatorKey || a.Action !== Decision + ":" + Task ||
      !/^[a-f0-9]{64}$/.test(Decision) || !/^[a-f0-9]{64}$/.test(Task) ||
      !/^[a-f0-9]{128}$/.test(a.Signature) || !/^[a-z0-9][a-z0-9_-]{0,47}$/.test(a.Label) ||
      !Number.isSafeInteger(a.MeasuredUnixMS) || a.MeasuredUnixMS < 0 ||
      !Number.isInteger(a.ConfidenceBP) || a.ConfidenceBP < 0 || a.ConfidenceBP > 10000) {
    throw new Error("invalid outcome attestation");
  }
  const evaluator = createPublicKey({
    key: Buffer.from("302a300506032b6570032100" + m.EvaluatorKey, "hex"),
    format: "der", type: "spki",
  });
  const body = bytes(["sensor-outcome/0.1", a.Action, a.Label, a.ConfidenceBP, a.MeasuredUnixMS]);
  if (!verify(null, body, evaluator, Buffer.from(a.Signature, "hex"))) {
    throw new Error("invalid evaluator signature");
  }
  fields.push(["outcome-evidence/0.1",Decision,Task,a.Action,a.Label,a.ConfidenceBP,a.MeasuredUnixMS,a.Signature]);
}
if (!/^[a-f0-9]{64}$/.test(members[0].Key) ||
    !/^[a-f0-9]{128}$/.test(e.Signature)) throw new Error("invalid key or signature encoding");
const key = createPublicKey({
  key: Buffer.from("302a300506032b6570032100" + members[0].Key, "hex"),
  format: "der", type: "spki",
});
if (hash(fields) !== e.ID || !verify(null, bytes(fields), key, Buffer.from(e.Signature, "hex"))) {
  throw new Error("invalid event ID or signature");
}
console.log(JSON.stringify({Event: e.ID, SignatureVerified: true, Verifier: "node:crypto"}));
