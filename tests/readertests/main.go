package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"

	"github.com/zwinslett/hotlog/egress"
	"github.com/zwinslett/hotlog/model"
)

func main() {
	db, err := sql.Open("sqlite", "hotlog.db")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()

	reader := egress.NewReader(db)

	laps, err := reader.GetLapsByTrack(11)
	if err != nil {
		log.Fatal(err)
	}

	for _, lap := range laps {
		fmt.Printf("%+v\n", lap)
	}
	gapData, err := reader.GetTheoreticalBestLapByTrack(11)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", gapData)

	trackName, err := reader.GetTrackName(11)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(trackName)

	testLap := model.LapHistoryData{
		LapTimeMS:              80000,
		Sector1TimeMSPart:      0,
		Sector1TimeMinutesPart: 0,
		Sector2TimeMSPart:      0,
		Sector2TimeMinutesPart: 0,
		Sector3TimeMSPart:      0,
		Sector3TimeMinutesPart: 0,
		ValidBitFlags:          0,
	}

	isPB, err := reader.IsPB(11, testLap)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("PB: %t\n", isPB)

	bestLap, err := reader.GetPB(11)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", bestLap)

	tracks, err := reader.GetAllTracks()
	if err != nil {
		log.Fatal(err)
	}

	for _, track := range tracks {
		fmt.Printf("%s\n", track.TrackName)
	}
}
