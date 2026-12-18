package main

import (
	"bicameral-protocol/local"
	"bicameral-protocol/peernet"
	"bicameral-protocol/protocol"
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Both the Unix control plane and the network transfer use the same local
// critical section so independent requests never replace one another's log.
type node struct {
	sync.Mutex
	ctx   context.Context
	store protocol.Store
}

func (n *node) paused() bool {
	_, err := os.Lstat("PEER_STOP")
	return n.ctx.Err() != nil || !os.IsNotExist(err)
}
func (n *node) Dispatch(args []string) (any, error) {
	n.Lock()
	defer n.Unlock()
	now := time.Now()
	if len(args) > 0 {
		switch args[0] {
		case "native-grant", "native-observe", "native-judge", "native-deliberate", "native-signal", "native-verify", "native-task", "native-outcome", "native-listen", "native-decide":
			return n.native(args, now)
		}
	}
	return n.store.Dispatch(args, n.paused(), now)
}
func (n *node) dispatchModel(args []string) (any, error) {
	if len(args) > 0 {
		switch args[0] {
		case "native-observe", "native-judge", "native-deliberate", "native-signal", "native-verify", "native-listen", "native-decide":
			return n.Dispatch(args)
		}
	}
	return nil, fmt.Errorf("operation unavailable on the model socket")
}

func (n *node) ApplyShared(mesh string, batch []protocol.Event, actors []string) (int, error) {
	n.Lock()
	defer n.Unlock()
	return n.store.ApplyShared(mesh, batch, actors, n.paused(), time.Now())
}

func serve(networkConfig string) error {
	path, err := local.PeerSocket()
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	n := node{ctx: ctx, store: protocol.NewPeerStore("meshes", "mesh-keys")}
	errs := make(chan error, 2)
	services := 0
	if networkConfig != "" {
		cfg, err := peernet.Load(networkConfig)
		if err != nil {
			return err
		}
		services++
		go func() {
			errs <- peernet.Run(ctx, cfg, &n)
			cancel()
		}()
	}
	if restricted := os.Getenv("BICAMERAL_NATIVE_SOCKET"); restricted != "" {
		services++
		go func() {
			errs <- local.ServeRestricted(ctx, restricted, n.dispatchModel)
			cancel()
		}()
	}
	result := local.Serve(ctx, path, n.Dispatch)
	cancel()
	for i := 0; i < services; i++ {
		if err := <-errs; err != nil && result == nil {
			result = err
		}
	}
	return result
}
func run(args []string) error {
	if len(args) == 1 && args[0] == "serve" {
		return serve("")
	}
	if len(args) == 3 && args[0] == "serve" && args[1] == "--network" {
		return serve(args[2])
	}
	if len(args) == 2 && args[0] == "keygen" {
		key, err := protocol.GenerateKey(args[1])
		if err == nil {
			fmt.Println(key)
		}
		return err
	}
	return fmt.Errorf("usage: bicameral-peer serve [--network CONFIG] | keygen FILE")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
