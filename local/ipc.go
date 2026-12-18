package local

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"regexp"
	"syscall"
	"time"
)

var instanceName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,20}$`)

func Socket() (string, error) {
	return socketFor(os.Getenv("BICAMERAL_INSTANCE"), "lab.sock")
}

func PeerSocket() (string, error) {
	return socketFor(os.Getenv("BICAMERAL_INSTANCE"), "peer.sock")
}

func socketFor(instance, socket string) (string, error) {
	dir := fmt.Sprintf("/tmp/krabb-bicameral-%d", os.Getuid())
	if instance != "" {
		if !instanceName.MatchString(instance) {
			return "", fmt.Errorf("invalid BICAMERAL_INSTANCE")
		}
		dir += "-" + instance
	}
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}
	s, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !s.IsDir() || s.Mode().Perm() != 0700 || int(s.Sys().(*syscall.Stat_t).Uid) != os.Getuid() {
		return "", fmt.Errorf("unsafe socket directory")
	}
	return dir + "/" + socket, nil
}

type Reply struct {
	Result json.RawMessage
	Error  string
}

func Call(args []string) (any, error) {
	return CallAt(os.Getenv("BICAMERAL_INSTANCE"), args)
}

func CallAt(instance string, args []string) (any, error) {
	return call(instance, "lab.sock", args)
}
func CallPeer(instance string, args []string) (any, error) {
	return call(instance, "peer.sock", args)
}
func call(instance, socket string, args []string) (any, error) {
	path, err := socketFor(instance, socket)
	if err != nil {
		return nil, err
	}
	return callSocket(path, args)
}

// CallNative uses the explicitly provisioned restricted adapter socket.
func CallNative(path string, args []string) (any, error) {
	return callSocket(path, args)
}

func callSocket(path string, args []string) (any, error) {
	c, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if err = json.NewEncoder(c).Encode(args); err != nil {
		return nil, err
	}
	var r Reply
	if err = json.NewDecoder(io.LimitReader(c, 16<<20)).Decode(&r); err != nil {
		return nil, err
	}
	if r.Error != "" {
		return nil, fmt.Errorf("%s", r.Error)
	}
	return r.Result, nil
}
