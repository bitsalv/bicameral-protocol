package local

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"
)

// Serve serializes requests on a private Unix socket. A store belongs to one
// process, so two requests cannot race to replace its snapshot.
func Serve(ctx context.Context, path string, dispatch func([]string) (any, error)) error {
	listener, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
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
	err := json.NewDecoder(io.LimitReader(conn, 256<<10)).Decode(&args)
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
