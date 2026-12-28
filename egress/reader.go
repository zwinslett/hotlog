// Package egress provides an interface for querying game data in the database.
package egress

import (
	"database/sql"
	_ "embed"

	"github.com/zwinslett/hotlog/model"
)

type Reader struct {
	db *sql.DB
}

func NewReader(db *sql.DB) *Reader {
	return &Reader{
		db: db,
	}
}

//go:embed queries/laps_by_track.sql
var lapsByTrackQuery string

func (r *Reader) GetLapsByTrack(trackID int8) ([]Lap, error) {
	rows, err := r.db.Query(lapsByTrackQuery, trackID)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	var laps []Lap
	for rows.Next() {
		var lap Lap
		err := rows.Scan(&lap.LapTime, &lap.Sector1Time, &lap.Sector2Time, &lap.Sector3Time, &lap.Date, &lap.TrackName, &lap.TrackID)
		if err != nil {
			return nil, err
		}
		laps = append(laps, lap)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return laps, nil
}

//go:embed queries/theoretical_best_lap.sql
var theoreticalBestLapQuery string

func (r *Reader) GetTheoreticalBestLapByTrack(trackID int8) (TheoreticalGap, error) {
	var data TheoreticalGap
	err := r.db.QueryRow(theoreticalBestLapQuery, trackID, trackID).Scan(
		&data.TheoreticalLap.Sector1Time,
		&data.TheoreticalLap.Sector2Time,
		&data.TheoreticalLap.Sector3Time,
		&data.TheoreticalLap.LapTime,
		&data.BestLap.Sector1Time,
		&data.BestLap.Sector2Time,
		&data.BestLap.Sector3Time,
		&data.BestLap.LapTime,
		&data.BestLap.Date,
		&data.GapToTheoretical,
		&data.BestLap.TrackName,
		&data.BestLap.TrackID,
		&data.TotalLaps,
	)
	return data, err
}

//go:embed queries/track_name_by_id.sql
var trackNameQuery string

func (r *Reader) GetTrackName(trackID int8) (string, error) {
	var name string
	err := r.db.QueryRow(trackNameQuery, trackID).Scan(&name)
	return name, err
}

//go:embed queries/is_lap_pb.sql
var isLapPBQuery string

func (r *Reader) IsPB(trackID int8, lap model.LapHistoryData) (bool, error) {
	var fasterLapExists bool
	err := r.db.QueryRow(isLapPBQuery, trackID, lap.LapTimeMS).Scan(&fasterLapExists)
	return !fasterLapExists, err
}

//go:embed queries/get_pb_by_track.sql
var getPBQuery string

func (r *Reader) GetPB(trackID int8) (Lap, error) {
	var bestLap Lap
	err := r.db.QueryRow(getPBQuery, trackID).Scan(
		&bestLap.TrackName,
		&bestLap.LapTime,
		&bestLap.Sector1Time,
		&bestLap.Sector2Time,
		&bestLap.Sector3Time,
		&bestLap.Date,
		&bestLap.TrackID,
	)

	return bestLap, err
}

//go:embed queries/get_all_pbs.sql
var getAllPBsQuery string

func (r *Reader) GetAllPBs() ([]Lap, error) {
	var pbLaps []Lap

	rows, err := r.db.Query(getAllPBsQuery)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = rows.Close()
	}()

	for rows.Next() {
		var pbLap Lap
		err := rows.Scan(&pbLap.TrackName, &pbLap.LapTime, &pbLap.Sector1Time, &pbLap.Sector2Time, &pbLap.Sector3Time, &pbLap.Date, &pbLap.TrackID)
		if err != nil {
			return nil, err
		}
		pbLaps = append(pbLaps, pbLap)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return pbLaps, nil
}

//go:embed queries/get_all_tracks.sql
var allTracksQuery string

func (r *Reader) GetAllTracks() ([]Track, error) {
	var tracks []Track

	rows, err := r.db.Query(allTracksQuery)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = rows.Close()
	}()

	for rows.Next() {
		var track Track
		err := rows.Scan(&track.TrackID, &track.TrackName)
		if err != nil {
			return nil, err
		}
		tracks = append(tracks, track)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return tracks, nil
}

//go:embed queries/get_time_based_report.sql
var timeBasedQuery string

func (r *Reader) GetTimeBasedLaps(days int) ([]Lap, error) {
	var laps []Lap

	rows, err := r.db.Query(timeBasedQuery, days)
	if err != nil {
		return nil, err
	}

	defer func() {
		_ = rows.Close()
	}()

	for rows.Next() {
		var lap Lap
		err := rows.Scan(&lap.TrackName, &lap.LapTime, &lap.Sector1Time, &lap.Sector2Time, &lap.Sector3Time, &lap.Date, &lap.TrackID)
		if err != nil {
			return nil, err
		}
		laps = append(laps, lap)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return laps, nil
}
