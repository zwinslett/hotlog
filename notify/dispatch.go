// Package notify provides clients the means to subscribe and react to event messages
package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
	"github.com/zwinslett/hotlog/egress"
	"github.com/zwinslett/hotlog/format"
	"github.com/zwinslett/hotlog/pubsub"
)

// Notifier is a generic interface for a client receiving text.
type Notifier interface {
	SendMessage(ctx context.Context, message string) error
}

type Dispatcher struct {
	nc     *nats.Conn
	client Notifier // a client should have SendMessage with a signature matching Notifier
	ctx    context.Context
	r      *egress.Reader
}

func NewDispatcher(nc *nats.Conn, client Notifier, ctx context.Context, r *egress.Reader) *Dispatcher {
	return &Dispatcher{
		nc:     nc,
		client: client,
		ctx:    ctx,
		r:      r,
	}
}

func (d *Dispatcher) SessionStartedMessage() error {
	_, sessionSubError := d.nc.Subscribe("session.started", func(msg *nats.Msg) {
		var message pubsub.SessionEvent
		jsonErr := json.Unmarshal(msg.Data, &message)

		if jsonErr != nil {
			log.Printf("failed: %v", jsonErr)
			return
		}

		trackName := d.getTrackName(message.TrackID)

		notifyErr := d.client.SendMessage(d.ctx,
			fmt.Sprintf("Session started at: %s", trackName))

		if notifyErr != nil {
			log.Printf("failed: %v", notifyErr)
		}
	})

	if sessionSubError != nil {
		return sessionSubError
	}
	return nil
}

func (d *Dispatcher) LapLoggedMessage() error {
	_, lapSubError := d.nc.Subscribe("lap.recorded", func(msg *nats.Msg) {
		var message pubsub.LapEvent
		jsonErr := json.Unmarshal(msg.Data, &message)

		if jsonErr != nil {
			log.Printf("failed: %v", jsonErr)
			return
		}

		trackName := d.getTrackName(message.TrackID)

		notifyErr := d.client.SendMessage(d.ctx,
			fmt.Sprintf("Lap recorded at %s. Time: %s", trackName, format.LapTimeToString(message.LapTime)))

		if notifyErr != nil {
			log.Printf("failed: %v", notifyErr)
		}
	})

	if lapSubError != nil {
		return lapSubError
	}
	return nil
}

func (d *Dispatcher) getTrackName(trackID int8) string {
	trackName, err := d.r.GetTrackName(trackID)
	if err != nil {
		log.Printf("Failed to look up name for id: %d: %v", trackID, err)
		return fmt.Sprintf("%d", trackID)
	}
	return trackName
}
