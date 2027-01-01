package report

import (
	"github.com/zwinslett/hotlog/egress"
)

func GenerateReport(laps []egress.Lap, periodType string, pbLaps []egress.Lap) (PeriodSummary, error) {
	pbTrackMap := make(map[int8]egress.Lap, len(pbLaps))
	for _, lap := range pbLaps {
		pbTrackMap[lap.TrackID] = lap
	}
	var summaries []TrackSummary
	for _, lap := range laps {
		found := false
		for _, summary := range summaries {
			if summary.TrackName == lap.TrackName {
				found = true
				break
			}
		}
		if !found {
			summaries = append(summaries, TrackSummary{TrackName: lap.TrackName})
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

		var bestLap, bestSector1, bestSector2, bestSector3 egress.Lap

		for j, lap := range filteredLaps {
			if j == 0 || lap.LapTime < bestLap.LapTime {
				bestLap = lap
			}
			if j == 0 || lap.Sector1Time < bestSector1.Sector1Time {
				bestSector1 = lap
			}
			if j == 0 || lap.Sector2Time < bestSector2.Sector2Time {
				bestSector2 = lap
			}
			if j == 0 || lap.Sector3Time < bestSector3.Sector3Time {
				bestSector3 = lap
			}
		}

		summaries[i].PeriodTheoreticalGap.TotalLaps = len(filteredLaps)
		summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector1Time = bestSector1.Sector1Time
		summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector2Time = bestSector2.Sector2Time
		summaries[i].PeriodTheoreticalGap.TheoreticalLap.Sector3Time = bestSector3.Sector3Time
		summaries[i].PeriodTheoreticalGap.BestLap = bestLap
		summaries[i].PeriodTheoreticalGap.TheoreticalLap.LapTime = bestSector1.Sector1Time + bestSector2.Sector2Time + bestSector3.Sector3Time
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
	var closest TrackSummary

	for i, summary := range summaries {
		if i == 0 || summary.DeltaToPB < closest.DeltaToPB {
			closest = summary
		}
	}

	periodSummary.ClosestToPBTrackID = closest.PeriodTheoreticalGap.BestLap.TrackID
	periodSummary.ClosestToPBTrackName = closest.TrackName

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
