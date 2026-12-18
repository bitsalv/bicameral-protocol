package local

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// Serve serializes requests on a private Unix socket. A store belongs to one
// process, so two requests cannot race to replace its snapshot.
func Serve(ctx context.Context, path string, dispatch func([]string) (any, error)) error {
	listener, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	return serveListener(ctx, listener, path, dispatch)
}

// ServeRestricted exposes a group-only socket in an operator-owned directory.
// Only the process owner can create, move or replace endpoints in that directory.
func ServeRestricted(ctx context.Context, path string, dispatch func([]string) (any, error)) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("restricted socket needs an absolute path")
	}
	info, err := os.Lstat(filepath.Dir(path))
	if err != nil {
		return err
	}
	stat := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || info.Mode().Perm() != 0710 || int(stat.Uid) != os.Geteuid() {
		return fmt.Errorf("restricted socket directory must be peer-owned with mode 0710")
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	defer listener.Close()
	if err := os.Chown(path, -1, int(stat.Gid)); err != nil {
		return err
	}
	if err := os.Chmod(path, 0660); err != nil {
		return err
	}
	return serveListener(ctx, listener, path, dispatch)
}

func serveListener(ctx context.Context, listener net.Listener, path string, dispatch func([]string) (any, error)) error {
	defer listener.Close()
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	fmt.Println("ready", path)
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		handle(conn, dispatch)
	}
}

func handle(conn net.Conn, dispatch func([]string) (any, error)) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	var args []string
	var reply Reply
	err := json.NewDecoder(io.LimitReader(conn, 640<<10)).Decode(&args)
	if err == nil {
		var result any
		result, err = dispatch(args)
		if err == nil {
			reply.Result, err = json.Marshal(result)
		}
	}
	if err != nil {
		reply.Error = err.Error()
	}
	_ = json.NewEncoder(conn).Encode(reply)
}
