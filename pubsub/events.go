package pubsub

type LapEvent struct {
	SessionID uint64 `json:"session_id"`
	LapNumber int    `json:"lap_number"`
	TrackID   int8   `json:"track_id"`
	LapTime   uint32 `json:"lap_time"`
	IsPB      bool   `json:"is_pb"`
}

type SessionEvent struct {
	TrackID   int8   `json:"track_id"`
	SessionID uint64 `json:"session_id"`
}
