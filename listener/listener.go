// Package listener provides an interface for intercepting and processing UDP telemetry.
package listener

import (
	"fmt"
	"log"
	"net"

	"github.com/zwinslett/hotlog/ingest"
	"github.com/zwinslett/hotlog/model"
	"github.com/zwinslett/hotlog/session"
)

func StartListener(port int, cache *session.Cache, writer *ingest.Writer) {
	conn, err := net.ListenPacket("udp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Printf("Failed to listen on %d: %v", port, err)
		return
	}

	defer func() {
		_ = conn.Close()
	}()

	buf := make([]byte, 2048)

	for {
		n, _, err := conn.ReadFrom(buf)
		if err != nil || n < 29 {
			continue
		}
		packetHeader := model.NewPacketHeader(buf)

		switch packetHeader.PacketID {
		case 1:
			sessionPacket := model.NewSessionPacket(buf)
			cache.SetSession(sessionPacket)
		case 11:
			sessionHistoryPacket := model.NewSessionHistoryPacket(buf)
			writer.WriteSessionHistory(sessionHistoryPacket)
		}
	}
}
