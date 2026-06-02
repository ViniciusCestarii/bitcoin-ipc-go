// Command go-bitcoin-ipc connects to a running Bitcoin node over a Unix socket
// and queries the current chain height using the Cap'n Proto IPC interface.
//
// It is a Go port of bitcoin-chain-ipc: bootstrap the Init interface, exchange
// thread maps via construct, create a server thread with makeThread, then call
// makeChain and getHeight using that thread as the call context.
package main

import (
	"context"
	"fmt"
	"net"
	"os"

	"capnproto.org/go/capnp/v3/rpc"

	messages "github.com/vinicius/go-bitcoin-ipc/gen/ipc/capnp"
	"github.com/vinicius/go-bitcoin-ipc/gen/ipc/capnp/mp"
)

// clientThreadMap is the ThreadMap the client hands to the server in construct.
// The server uses it to spawn threads for callbacks into the client. getHeight
// makes no callbacks, so these implementations just need to be present.
type clientThreadMap struct{}

func (clientThreadMap) MakeThread(ctx context.Context, call mp.ThreadMap_makeThread) error {
	res, err := call.AllocResults()
	if err != nil {
		return err
	}
	return res.SetResult(mp.Thread_ServerToClient(clientThread{}))
}

type clientThread struct{}

func (clientThread) GetName(ctx context.Context, call mp.Thread_getName) error {
	res, err := call.AllocResults()
	if err != nil {
		return err
	}
	return res.SetResult("client")
}

func run(sockPath string) error {
	ctx := context.Background()

	conn, err := net.Dial("unix", sockPath)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}

	rpcConn := rpc.NewConn(rpc.NewStreamTransport(conn), nil)
	defer rpcConn.Close()

	// Bootstrap the remote Init interface.
	init := messages.Init(rpcConn.Bootstrap(ctx))
	defer init.Release()

	// Exchange thread maps with the server.
	constructFut, release := init.Construct(ctx, func(p messages.Init_construct_Params) error {
		return p.SetThreadMap(mp.ThreadMap_ServerToClient(clientThreadMap{}))
	})
	defer release()
	constructRes, err := constructFut.Struct()
	if err != nil {
		return fmt.Errorf("construct: %w", err)
	}
	serverThreadMap := constructRes.ThreadMap()

	// Create a server-side thread we'll use for all calls.
	makeThreadFut, release := serverThreadMap.MakeThread(ctx, func(p mp.ThreadMap_makeThread_Params) error {
		return p.SetName("client")
	})
	defer release()
	makeThreadRes, err := makeThreadFut.Struct()
	if err != nil {
		return fmt.Errorf("makeThread: %w", err)
	}
	serverThread := makeThreadRes.Result()

	// Get the Chain interface, passing the server thread as context.
	chainFut, release := init.MakeChain(ctx, func(p messages.Init_makeChain_Params) error {
		c, err := p.NewContext()
		if err != nil {
			return err
		}
		return c.SetThread(serverThread)
	})
	defer release()
	chain := chainFut.Result()

	// Query chain height.
	heightFut, release := chain.GetHeight(ctx, func(p messages.Chain_getHeight_Params) error {
		c, err := p.NewContext()
		if err != nil {
			return err
		}
		return c.SetThread(serverThread)
	})
	defer release()
	heightRes, err := heightFut.Struct()
	if err != nil {
		return fmt.Errorf("getHeight: %w", err)
	}

	if heightRes.HasResult() {
		fmt.Printf("Chain height: %d\n", heightRes.Result())
	} else {
		fmt.Println("No chain height available")
	}
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: go-bitcoin-ipc <path-to-node.sock>")
		os.Exit(1)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
