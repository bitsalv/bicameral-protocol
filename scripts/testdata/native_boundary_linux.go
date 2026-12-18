// Run this fixture as root in a disposable Linux environment. It starts the
// peer and adapters under distinct identities and cleans up its own state.
package main

import (
	"bicameral-protocol/local"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type object = map[string]any

func require(condition bool, detail any) {
	if !condition {
		panic(detail)
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func encode(value any) []byte {
	encoded, err := json.Marshal(value)
	must(err)
	return encoded
}

func decode(raw []byte, target any) {
	must(json.Unmarshal(raw, target))
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "probe" {
		_, err := local.CallNative(os.Args[2], []string{"native-grant", "demo", "forged", "{}"})
		fmt.Println(err)
		return
	}
	require(len(os.Args) == 3, "usage: boundary PEER PLUGIN")
	peerBinary, pluginBinary := os.Args[1], os.Args[2]
	self, err := os.Executable()
	must(err)
	work, err := os.MkdirTemp("", "bicameral-boundary-")
	must(err)
	defer os.RemoveAll(work)
	must(os.Chmod(work, 0755))
	const owner, adapter, outsider, shared = 65534, 65533, 65532, 65000
	const outsiderGroup = 65001
	peerDir, modelDir := filepath.Join(work, "peer"), filepath.Join(work, "model")
	must(os.Mkdir(peerDir, 0700))
	must(os.Chown(peerDir, owner, shared))
	must(os.Mkdir(modelDir, 0710))
	must(os.Chown(modelDir, owner, shared))
	socket := filepath.Join(modelDir, "native.sock")
	ownerSocket := "/tmp/krabb-bicameral-65534-boundary/peer.sock"
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	command := func(uid, gid uint32, executable string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, executable, args...)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "BICAMERAL_INSTANCE=boundary"}
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: gid}}
		return cmd
	}
	keys := filepath.Join(peerDir, "mesh-keys", "demo")
	must(os.MkdirAll(keys, 0700))
	for _, path := range []string{filepath.Dir(keys), keys} {
		must(os.Chown(path, owner, shared))
	}
	var members []object
	for _, actor := range []string{"anna", "bruno"} {
		key := filepath.Join(keys, actor+".seed")
		result, err := command(owner, shared, peerBinary, "keygen", key).Output()
		must(err)
		members = append(members, object{"ID": actor, "Key": strings.TrimSpace(string(result))})
	}

	peer := command(owner, shared, peerBinary, "serve")
	peer.Dir = peerDir
	peer.Env = append(peer.Env, "BICAMERAL_NATIVE_SOCKET="+socket)
	peer.Stderr = os.Stderr
	must(peer.Start())
	defer func() {
		_ = peer.Process.Signal(syscall.SIGTERM)
		_ = peer.Wait()
	}()
	for attempts := 0; ; attempts++ {
		_, model := os.Stat(socket)
		_, operator := os.Stat(ownerSocket)
		if model == nil && operator == nil {
			break
		}
		require(attempts < 100, "peer sockets did not become ready")
		time.Sleep(25 * time.Millisecond)
	}

	manifest := object{"Version": "bicameral/0.1-slow", "Seed": 5, "PeriodMS": 50000,
		"EpochUnixMS": time.Now().UnixMilli(), "Members": members, "Edges": [][2]string{{"anna", "bruno"}}}
	cli := func(op string, args ...string) []byte {
		params := append([]string{"mesh", op, "demo"}, args...)
		out, err := command(owner, shared, pluginBinary, params...).CombinedOutput()
		require(err == nil, string(out))
		return out
	}
	cli("init", string(encode(manifest)))
	session := "boundary"
	cli("native-grant", session, string(encode(object{"Actor": "anna", "Target": "bruno", "Beat": 0,
		"RequireJudgment": true, "InlineObservation": true,
		"Observation": object{"Label": "east", "ConfidenceBP": 9900}})))
	for _, identity := range [][2]uint32{{adapter, shared}, {outsider, outsiderGroup}} {
		for _, path := range []string{filepath.Join(keys, "anna.seed"), ownerSocket} {
			probe := command(identity[0], identity[1], "/bin/sh", "-c", `test -r "$1"`, "probe", path)
			require(probe.Run() != nil, "model identity could read operator resource")
		}
	}
	rpc := func(uid, gid uint32, session, method string, args object) object {
		var input bytes.Buffer
		enc := json.NewEncoder(&input)
		must(enc.Encode(object{"jsonrpc": "2.0", "id": 0, "method": "hello"}))
		must(enc.Encode(object{"jsonrpc": "2.0", "id": 1, "method": method,
			"params": object{"Host": object{"Session": session, "Turn": "test-turn"}, "Arguments": args}}))
		cmd := command(uid, gid, pluginBinary)
		cmd.Env = append(cmd.Env, "BICAMERAL_NATIVE_SOCKET="+socket, "BICAMERAL_NATIVE_MESH=demo")
		cmd.Stdin = &input
		out, err := cmd.CombinedOutput()
		require(err == nil, string(out))
		dec := json.NewDecoder(bytes.NewReader(out))
		var hello, reply object
		must(dec.Decode(&hello))
		must(dec.Decode(&reply))
		return reply
	}
	message := func(reply object) string { return reply["error"].(map[string]any)["message"].(string) }
	normalize := func(reply object) object {
		var payload object
		decode([]byte(reply["result"].(map[string]any)["text"].(string)), &payload)
		return payload
	}
	judgment := object{"label": "east"}
	require(strings.Contains(message(rpc(adapter, shared, "unknown", "bicameral_deliberate", judgment)),
		"unauthorized"), "unprovisioned session accepted")
	require(strings.Contains(message(rpc(outsider, outsiderGroup, session, "bicameral_deliberate", judgment)),
		"permission denied"), "uncredentialed identity reached the group socket")
	view := normalize(rpc(adapter, shared, session, "bicameral_deliberate", judgment))["view"]
	receipt := normalize(rpc(adapter, shared, session, "bicameral_decide", object{"view": view, "choice": "A"}))
	var events []string
	decode(cli("ids"), &events)
	require(len(events) == 1 && strings.Contains(string(encode(receipt)), events[0]), "signed decision absent")
	out, err := command(adapter, shared, self, "probe", socket).Output()
	must(err)
	require(strings.Contains(string(out), "operation unavailable on the model socket"), "raw operator command accepted")
	var event object
	decode(cli("event", events[0]), &event)
	fmt.Println(string(encode(object{"Manifest": manifest, "Event": event, "adapter_uid": adapter,
		"signing_peer_uid": owner, "outsider_uid": outsider, "key_read_blocked": true,
		"operator_socket_blocked": true, "group_socket_outsider_blocked": true,
		"unprovisioned_session_blocked": true, "raw_operator_command_blocked": true})))
}
