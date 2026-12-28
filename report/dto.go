package report

import "github.com/zwinslett/hotlog/egress"

type TrackSummary struct {
	TrackName            string
	PeriodPB             bool
	PeriodTheoreticalGap egress.TheoreticalGap
	DeltaToPB            int32
}

type PeriodSummary struct {
	PeriodType           string
	ClosestToPBTrackName string
	ClosestToPBTrackID   int8
	PBCount              int
	TrackSummaries       []TrackSummary
}
