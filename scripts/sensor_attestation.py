"""Isolated test evaluator Ed25519 helpers."""
import json
import subprocess
import time

def make_evaluator(path):
    return subprocess.check_output(["node", "--input-type=module", "-e", """
        import { generateKeyPairSync } from 'node:crypto';
        import { writeFileSync } from 'node:fs';
        const { publicKey, privateKey } = generateKeyPairSync('ed25519');
        writeFileSync(process.argv[1], privateKey.export({format:'pem', type:'pkcs8'}), {mode:0o600});
        console.log(publicKey.export({format:'der', type:'spki'}).subarray(-32).toString('hex'));
    """, path], text=True, timeout=10).strip()


def attest(path, action, observation):
    statement = dict(Action=action, Label=observation["Label"], ConfidenceBP=observation["ConfidenceBP"],
                     MeasuredUnixMS=time.time_ns() // 1_000_000)
    statement["Signature"] = subprocess.check_output(["node", "--input-type=module", "-e", """
        import { sign } from 'node:crypto';
        import { readFileSync } from 'node:fs';
        const e = JSON.parse(readFileSync(0,'utf8'));
        const body = ['sensor-outcome/0.1', e.Action, e.Label, e.ConfidenceBP, e.MeasuredUnixMS];
        console.log(sign(null, Buffer.from(JSON.stringify(body)), readFileSync(process.argv[1])).toString('hex'));
    """, path], input=json.dumps(statement,separators=(",",":")), text=True, timeout=10).strip()
    return statement
