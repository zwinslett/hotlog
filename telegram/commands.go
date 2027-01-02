package telegram

import (
	"context"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/zwinslett/hotlog/format"
	"github.com/zwinslett/hotlog/report"

	"github.com/zwinslett/hotlog/egress"
)

type Command = string

const (
	Tracks Command = "/tracks"
	Weekly Command = "/weekly"
)

type Handler struct {
	client     *Client
	r          *egress.Reader
	trackCache []egress.Track
}

func NewHandler(client *Client, r *egress.Reader) (*Handler, error) {
	tracks, err := r.GetAllTracks()
	if err != nil {
		return nil, err
	}
	return &Handler{
		client:     client,
		r:          r,
		trackCache: tracks,
	}, nil
}

func (h *Handler) handle(ctx context.Context, result Result) error {
	var trackNames []string
	for _, track := range h.trackCache {
		trackNames = append(trackNames, "/"+strings.ReplaceAll(track.TrackName, " ", ""))
	}
	switch result.Message.Text {
	case Tracks:
		return h.client.SendMessage(ctx, strings.Join(trackNames, "\n"))
	case Weekly:
		pbLaps, err := h.r.GetAllPBs()
		if err != nil {
			return h.client.SendMessage(ctx, "Error querying db.")
		}
		reportLaps, err := h.r.GetTimeBasedLaps(7)
		if err != nil {
			return h.client.SendMessage(ctx, "Error Querying db.")
		}
		reportData := report.GenerateReport(reportLaps, "Weekly", pbLaps)
		reportMessage := report.ReportToString(reportData)
		return h.client.SendMessage(ctx, reportMessage)
	default:
		if slices.Contains(trackNames, result.Message.Text) {
			for _, track := range h.trackCache {
				if "/"+strings.ReplaceAll(track.TrackName, " ", "") == result.Message.Text {
					pb, err := h.r.GetPB(track.TrackID)
					if err != nil {
						return h.client.SendMessage(ctx, "Error querying db.")
					}
					theoreticalBest, err := h.r.GetTheoreticalBestLapByTrack(track.TrackID)
					if err != nil {
						return h.client.SendMessage(ctx, "Error querying db.")
					}
					return h.client.SendMessage(ctx, fmt.Sprintf("Personal Best at %s: %s\n Theoretical Best: %s(%s off)", track.TrackName, format.LapTimeToString(pb.LapTime), format.LapTimeToString(theoreticalBest.TheoreticalLap.LapTime), format.LapTimeToString(theoreticalBest.GapToTheoretical)))
				}
			}
		}
		return h.client.SendMessage(ctx, "Unsupported Command")
	}
}

func (h *Handler) Poll(ctx context.Context) {
	offset := 0
	for {
		results, err := h.client.GetUpdates(ctx, 10, 60, offset)
		if err != nil {
			log.Println(err)
			continue
		}
		for _, result := range results {
			err := h.handle(ctx, result)
			if err != nil {
				log.Println(err)
				continue
			}
			offset = int(result.UpdateID) + 1
		}
	}
}
