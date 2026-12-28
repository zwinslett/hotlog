package egress

type Lap struct {
	TrackName   string
	TrackID     int8
	LapTime     uint32
	Sector1Time uint32
	Sector2Time uint32
	Sector3Time uint32
	Date        int64
}

type TheoreticalLap struct {
	Sector1Time uint32
	Sector2Time uint32
	Sector3Time uint32
	LapTime     uint32
}

type TheoreticalGap struct {
	TheoreticalLap   TheoreticalLap
	BestLap          Lap
	GapToTheoretical uint32
	TotalLaps        int
}

type Track struct {
	TrackName string
	TrackID   int8
}
