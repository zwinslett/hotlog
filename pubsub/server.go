// Package pubsub configures our nats server
package pubsub

import (
	"fmt"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
	natsgo "github.com/nats-io/nats.go"
)

func StartEmbedded() (*natsserver.Server, *natsgo.Conn, error) {
	ns, err := natsserver.NewServer(&natsserver.Options{
		DontListen: true,
	})
	if err != nil {
		return nil, nil, err
	}
	go ns.Start()

	if !ns.ReadyForConnections(5 * time.Second) {
		return nil, nil, fmt.Errorf("nats server didn't start in time")
	}

	nc, err := natsgo.Connect(natsgo.DefaultURL, natsgo.InProcessServer(ns))
	if err != nil {
		ns.Shutdown()
		return nil, nil, err
	}

	return ns, nc, nil
}
