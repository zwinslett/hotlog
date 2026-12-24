// Package session provides a mechanism for tracking what a user is doing in game.
package session

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/nats-io/nats.go"
	"github.com/zwinslett/hotlog/model"
	"github.com/zwinslett/hotlog/pubsub"
)

type Session struct {
	TrackID     int8
	SessionType uint8
	SessionUID  uint64
}

// Cache tracks the current state of the session, e.g., what track you're racing on or what type of session it is.
type Cache struct {
	mu      sync.RWMutex
	session Session
	nc      *nats.Conn
}

func NewCache(nc *nats.Conn) *Cache {
	return &Cache{nc: nc}
}

func (c *Cache) CurrentSessionState(sessionUID uint64) (Session, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if sessionUID != c.session.SessionUID {
		return Session{}, false
	}
	return c.session, true
}

func (c *Cache) SetSession(sessionPacket model.SessionPacket) {
	sessionUID := sessionPacket.PacketHeader.SessionUID
	c.mu.Lock()
	isNewSession := sessionUID != c.session.SessionUID

	c.session = Session{
		TrackID:     sessionPacket.TrackID,
		SessionType: sessionPacket.SessionType,
		SessionUID:  sessionUID,
	}
	c.mu.Unlock()
	// if this is a new time trial session (type 18) then publish an event if the server is there
	if isNewSession && sessionPacket.SessionType == 18 && c.nc != nil {
		payload, _ := json.Marshal(pubsub.SessionEvent{
			TrackID:   sessionPacket.TrackID,
			SessionID: sessionUID,
		})
		err := c.nc.Publish("session.started", payload)
		if err != nil {
			log.Printf("failed to publish session.started: %v", err)
		}
	}
}
