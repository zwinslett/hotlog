package report

import (
	"cmp"
	"slices"

	"github.com/zwinslett/hotlog/egress"
)

func GenerateReport(laps []egress.Lap, periodType string, pbLaps []egress.Lap) (PeriodSummary, error) {
	pbTrackMap := make(map[int8]egress.Lap, len(pbLaps))
	for _, lap := range pbLaps {
		pbTrackMap[lap.TrackID] = lap
	}
	var summaries []TrackSummary
	for _, lap := range laps {
		exists := slices.ContainsFunc(summaries, func(s TrackSummary) bool {
			return s.TrackName == lap.TrackName
		})
		if !exists {
			summaries = append(summaries, TrackSummary{
				TrackName: lap.TrackName,
			})
		}
	}
	for i := range summaries {
		var isPB bool
		trackName := summaries[i].TrackName
		var filteredLaps []egress.Lap
		for _, lap := range laps {
			if lap.TrackName == trackName {
				filteredLaps = append(filteredLaps, lap)
			}
		}
		summaries[i].PeriodTheoreticalGap.TotalLaps = len(filteredLaps)
		summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector1Time = slices.MinFunc(filteredLaps, func(a, b egress.Lap) int {
			return cmp.Compare(a.Sector1Time, b.Sector1Time)
		}).Sector1Time
		summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector2Time = slices.MinFunc(filteredLaps, func(a, b egress.Lap) int {
			return cmp.Compare(a.Sector2Time, b.Sector2Time)
		}).Sector2Time
		summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector3Time = slices.MinFunc(filteredLaps, func(a, b egress.Lap) int {
			return cmp.Compare(a.Sector3Time, b.Sector3Time)
		}).Sector3Time
		summaries[i].PeriodTheoreticalGap.BestLap = slices.MinFunc(filteredLaps, func(a, b egress.Lap) int {
			return cmp.Compare(a.LapTime, b.LapTime)
		})
		summaries[i].PeriodTheoreticalGap.TheoreticalLap.LapTime = summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector1Time + summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector2Time + summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector3Time
		summaries[i].PeriodTheoreticalGap.GapToTheoretical = summaries[i].PeriodTheoreticalGap.BestLap.LapTime - summaries[i].PeriodTheoreticalGap.TheoreticalLap.LapTime

		for _, lap := range filteredLaps {
			_, ok := pbTrackMap[lap.TrackID]
			if ok {
				if pbTrackMap[lap.TrackID].LapTime >= lap.LapTime {
					isPB = true
				}
				if isPB {
					break
				}

			}
		}
		summaries[i].PeriodPB = isPB
		pbLap := pbTrackMap[summaries[i].PeriodTheoreticalGap.BestLap.TrackID]

		summaries[i].DeltaToPB = int32(summaries[i].PeriodTheoreticalGap.BestLap.LapTime) - int32(pbLap.LapTime)
	}

	var periodSummary PeriodSummary

	periodSummary.ClosestToPBTrackID = slices.MinFunc(summaries, func(a, b TrackSummary) int {
		return cmp.Compare(a.DeltaToPB, b.DeltaToPB)
	}).PeriodTheoreticalGap.BestLap.TrackID

	periodSummary.ClosestToPBTrackName = slices.MinFunc(summaries, func(a, b TrackSummary) int {
		return cmp.Compare(a.DeltaToPB, b.DeltaToPB)
	}).TrackName

	var numOfPBs int
	for _, summary := range summaries {
		if summary.PeriodPB {
			numOfPBs++
		}
	}
	periodSummary.PBCount = numOfPBs
	periodSummary.PeriodType = periodType
	periodSummary.TrackSummaries = summaries

	return periodSummary, nil
}
