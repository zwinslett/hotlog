// Package ingest provides an interface for writing game data to a database.
package ingest

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"

	"github.com/zwinslett/hotlog/egress"
	"github.com/zwinslett/hotlog/model"
	"github.com/zwinslett/hotlog/pubsub"
	"github.com/zwinslett/hotlog/session"

	_ "modernc.org/sqlite"
)

type Writer struct {
	db      *sql.DB
	session *session.Cache
	nc      *nats.Conn
	r       *egress.Reader
}

func NewWriter(db *sql.DB, cache *session.Cache, nc *nats.Conn, r *egress.Reader) *Writer {
	return &Writer{
		db:      db,
		session: cache,
		nc:      nc,
		r:       r,
	}
}

//go:embed commands/insert_laps.sql
var insertLaps string

func (w *Writer) insertLaps(sessionUID uint64, lapNum int, trackID int8, lap model.LapHistoryData) error {
	sector1 := uint32(lap.Sector1TimeMinutesPart)*60000 + uint32(lap.Sector1TimeMSPart)
	sector2 := uint32(lap.Sector2TimeMinutesPart)*60000 + uint32(lap.Sector2TimeMSPart)
	sector3 := uint32(lap.Sector3TimeMinutesPart)*60000 + uint32(lap.Sector3TimeMSPart)

	// check if the incoming lap is a personal best before inserting it into the database
	isPB, err := w.r.IsPB(trackID, lap)
	if err != nil {
		return err
	}

	result, err := w.db.Exec(
		insertLaps,
		int64(sessionUID), trackID, lapNum, lap.LapTimeMS, sector1, sector2, sector3,
	)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return nil
	}
	// slightly redundant to have two publishers, but this prevents future consumers from needing to do calculation
	if w.nc != nil && isPB {
		payload, _ := json.Marshal(pubsub.LapEvent{
			SessionID: sessionUID,
			LapNumber: lapNum,
			TrackID:   trackID,
			LapTime:   lap.LapTimeMS,
			IsPB:      isPB,
		})
		err := w.nc.Publish("pb.recorded", payload)
		if err != nil {
			log.Printf("failed to publish pb.recorded: %v", err)
		}
	}

	if w.nc != nil {
		payload, _ := json.Marshal(pubsub.LapEvent{
			SessionID: sessionUID,
			LapNumber: lapNum,
			TrackID:   trackID,
			LapTime:   lap.LapTimeMS,
			IsPB:      isPB,
		})
		err := w.nc.Publish("lap.recorded", payload)
		if err != nil {
			log.Printf("failed to publish lap.recorded: %v", err)
		}
	}
	return nil
}

func (w *Writer) WriteSessionHistory(sessionHistoryPacket model.SessionHistoryPacket) {
	sessionUID := sessionHistoryPacket.PacketHeader.SessionUID
	if sessionUID == 0 {
		return
	}
	if sessionHistoryPacket.CarIndex != sessionHistoryPacket.PacketHeader.PlayerCarIndex {
		return
	}
	state, match := w.session.CurrentSessionState(sessionUID)
	if !match || state.SessionType != 18 {
		return
	}
	limit := int(sessionHistoryPacket.NumLaps)
	if limit > len(sessionHistoryPacket.LapHistoryData) {
		limit = len(sessionHistoryPacket.LapHistoryData)
	}
	for i := 0; i < limit; i++ {
		lap := sessionHistoryPacket.LapHistoryData[i]
		if lap.LapTimeMS == 0 {
			continue
		}
		err := w.insertLaps(sessionUID, i+1, state.TrackID, lap)
		if err != nil {
			log.Println(err)
		}
	}
}
