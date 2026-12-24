// Package model defines the data model for game data.
package model

import (
	"encoding/binary"
	"math"
)

// PacketHeader represents 29 bytes
type PacketHeader struct {
	PacketFormat            uint16
	GameYear                uint8
	GameMajorVersion        uint8
	GameMinorVersion        uint8
	PacketVersion           uint8
	PacketID                uint8
	SessionUID              uint64
	SessionTime             float32
	FrameIdentifier         uint32
	OverallFrameIdentifier  uint32
	PlayerCarIndex          uint8
	SecondaryPlayerCarIndex uint8
}

func NewPacketHeader(buf []byte) PacketHeader {
	return PacketHeader{
		PacketFormat:            binary.LittleEndian.Uint16(buf[0:]),
		GameYear:                buf[2],
		GameMajorVersion:        buf[3],
		GameMinorVersion:        buf[4],
		PacketVersion:           buf[5],
		PacketID:                buf[6],
		SessionUID:              binary.LittleEndian.Uint64(buf[7:]),
		SessionTime:             math.Float32frombits(binary.LittleEndian.Uint32(buf[15:])),
		FrameIdentifier:         binary.LittleEndian.Uint32(buf[19:]),
		OverallFrameIdentifier:  binary.LittleEndian.Uint32(buf[23:]),
		PlayerCarIndex:          buf[27],
		SecondaryPlayerCarIndex: buf[28],
	}
}

// CarTelemetryData represents 59 bytes
type CarTelemetryData struct {
	Speed                   uint16
	Throttle                float32
	Steer                   float32
	Brake                   float32
	Clutch                  uint8
	Gear                    int8
	EngineRPM               uint16
	DRS                     uint8
	RevLightsPercent        uint8
	RevLightsBitValue       uint16
	BrakesTemperature       [4]uint16
	TyresSurfaceTemperature [4]uint8
	TyresInnerTemperature   [4]uint8
	EngineTemperature       uint8
	TyresPressure           [4]float32
	SurfaceType             [4]uint8
}

func parseUint8Array(buf []byte, start int) [4]uint8 {
	var arr [4]uint8
	for i := range 4 {
		arr[i] = buf[start]
		start++
	}
	return arr
}

func parseUint16Array(buf []byte, start int) [4]uint16 {
	var arr [4]uint16
	for i := range 4 {
		end := start + 2
		arr[i] = binary.LittleEndian.Uint16(buf[start:end])
		start += 2
	}
	return arr
}

func parseFloat32Array(buf []byte, start int) [4]float32 {
	var arr [4]float32
	for i := range 4 {
		end := start + 4
		arr[i] = math.Float32frombits(binary.LittleEndian.Uint32(buf[start:end]))
		start += 4
	}
	return arr
}

func NewCarTelemetryData(buf []byte) CarTelemetryData {
	return CarTelemetryData{
		Speed:                   binary.LittleEndian.Uint16(buf[0:]),
		Throttle:                math.Float32frombits(binary.LittleEndian.Uint32(buf[2:])),
		Steer:                   math.Float32frombits(binary.LittleEndian.Uint32(buf[6:])),
		Brake:                   math.Float32frombits(binary.LittleEndian.Uint32(buf[10:])),
		Clutch:                  buf[14],
		Gear:                    int8(buf[15]),
		EngineRPM:               binary.LittleEndian.Uint16(buf[16:]),
		DRS:                     buf[18],
		RevLightsPercent:        buf[19],
		RevLightsBitValue:       binary.LittleEndian.Uint16(buf[20:]),
		BrakesTemperature:       parseUint16Array(buf, 22),
		TyresSurfaceTemperature: parseUint8Array(buf, 30),
		TyresInnerTemperature:   parseUint8Array(buf, 34),
		EngineTemperature:       buf[38],
		TyresPressure:           parseFloat32Array(buf, 39),
		SurfaceType:             parseUint8Array(buf, 55),
	}
}

func carTelemetryParser(buf []byte) [24]CarTelemetryData {
	var data [24]CarTelemetryData

	// Decode each cars telemetry which starts at location 29 and extends 59 bytes 24 times.
	for i := range 24 {
		start := 29 + (i * 59)
		end := start + 59
		data[i] = NewCarTelemetryData(buf[start:end])
	}
	return data
}

// CarTelemetryPacket represents 1448 bytes
type CarTelemetryPacket struct {
	PacketHeader                 PacketHeader
	CarTelemetryData             [24]CarTelemetryData // 59 * 24 = 1416
	MFDPanelIndex                uint8
	MFDPanelIndexSecondaryPlayer uint8
	SuggestedGear                int8
}

func NewCarTelemetryPacket(buf []byte) CarTelemetryPacket {
	return CarTelemetryPacket{
		PacketHeader:                 NewPacketHeader(buf),
		CarTelemetryData:             carTelemetryParser(buf),
		MFDPanelIndex:                buf[1445],
		MFDPanelIndexSecondaryPlayer: buf[1446],
		SuggestedGear:                int8(buf[1447]),
	}
}

// TimeTrialData represents 25 bytes
type TimeTrialData struct {
	CarID               uint8
	TeamID              uint16
	LapTime             uint32 // ms
	Sector1Time         uint32 // ms
	Sector2Time         uint32 // ms
	Sector3Time         uint32 // ms
	TractionControl     uint8
	GearBoxAssist       uint8
	AntiLockbrakes      uint8
	EqualCarPerformance uint8
	CustomSetup         uint8
	Valid               uint8
}

// TimeTrialPacket represents 104 bytes
type TimeTrialPacket struct {
	PacketHeader      PacketHeader
	PlayerSessionBest TimeTrialData
	PersonalBest      TimeTrialData
	RivalData         TimeTrialData
}

func timeTrialParser(buf []byte) TimeTrialData {
	return TimeTrialData{
		CarID:               buf[0],
		TeamID:              binary.LittleEndian.Uint16(buf[1:]),
		LapTime:             binary.LittleEndian.Uint32(buf[3:]),
		Sector1Time:         binary.LittleEndian.Uint32(buf[7:]),
		Sector2Time:         binary.LittleEndian.Uint32(buf[11:]),
		Sector3Time:         binary.LittleEndian.Uint32(buf[15:]),
		TractionControl:     buf[19],
		GearBoxAssist:       buf[20],
		AntiLockbrakes:      buf[21],
		EqualCarPerformance: buf[22],
		CustomSetup:         buf[23],
		Valid:               buf[24],
	}
}

func NewTimeTrialPacket(buf []byte) TimeTrialPacket {
	return TimeTrialPacket{
		PacketHeader:      NewPacketHeader(buf),
		PlayerSessionBest: timeTrialParser(buf[29:54]),
		PersonalBest:      timeTrialParser(buf[54:79]),
		RivalData:         timeTrialParser(buf[79:104]),
	}
}

// LapHistoryData represents 14 bytes
type LapHistoryData struct {
	LapTimeMS              uint32
	Sector1TimeMSPart      uint16
	Sector1TimeMinutesPart uint8
	Sector2TimeMSPart      uint16
	Sector2TimeMinutesPart uint8
	Sector3TimeMSPart      uint16
	Sector3TimeMinutesPart uint8
	ValidBitFlags          uint8
}

func newLapHistoryData(buf []byte) LapHistoryData {
	return LapHistoryData{
		LapTimeMS:              binary.LittleEndian.Uint32(buf[0:]),
		Sector1TimeMSPart:      binary.LittleEndian.Uint16(buf[4:]),
		Sector1TimeMinutesPart: buf[6],
		Sector2TimeMSPart:      binary.LittleEndian.Uint16(buf[7:]),
		Sector2TimeMinutesPart: buf[9],
		Sector3TimeMSPart:      binary.LittleEndian.Uint16(buf[10:]),
		Sector3TimeMinutesPart: buf[12],
		ValidBitFlags:          buf[13],
	}
}

func lapHistoryParser(buf []byte) [100]LapHistoryData {
	var data [100]LapHistoryData

	for i := range 100 {
		start := 36 + (i * 14)
		end := start + 14
		data[i] = newLapHistoryData(buf[start:end])
	}
	return data
}

// TyreStintHistoryData represents 3 bytes
type TyreStintHistoryData struct {
	EndLap             uint8
	TyreActualCompound uint8
	TyreVisualCompound uint8
}

func newTyreStintHistoryData(buf []byte) TyreStintHistoryData {
	return TyreStintHistoryData{
		EndLap:             buf[0],
		TyreActualCompound: buf[1],
		TyreVisualCompound: buf[2],
	}
}

func tyreStintHistoryParser(buf []byte) [8]TyreStintHistoryData {
	var data [8]TyreStintHistoryData

	for i := range 8 {
		start := 1436 + (i * 3)
		end := start + 3
		data[i] = newTyreStintHistoryData(buf[start:end])
	}
	return data
}

// SessionHistoryPacket represents 1460 bytes
type SessionHistoryPacket struct {
	PacketHeader         PacketHeader
	CarIndex             uint8
	NumLaps              uint8
	NumTyreStints        uint8
	BestLapTimeNum       uint8
	BestSector1LapNum    uint8
	BestSector2LapNum    uint8
	BestSector3LapNum    uint8
	LapHistoryData       [100]LapHistoryData     // 100 * 14 = 1400 bytes
	TyreStintHistoryData [8]TyreStintHistoryData // 8 * 3 = 24 bytes
}

func NewSessionHistoryPacket(buf []byte) SessionHistoryPacket {
	return SessionHistoryPacket{
		PacketHeader:         NewPacketHeader(buf),
		CarIndex:             buf[29],
		NumLaps:              buf[30],
		NumTyreStints:        buf[31],
		BestLapTimeNum:       buf[32],
		BestSector1LapNum:    buf[33],
		BestSector2LapNum:    buf[34],
		BestSector3LapNum:    buf[35],
		LapHistoryData:       lapHistoryParser(buf),
		TyreStintHistoryData: tyreStintHistoryParser(buf),
	}
}

type SessionPacket struct {
	PacketHeader PacketHeader
	SessionType  uint8
	TrackID      int8
	GameMode     uint8
}

func NewSessionPacket(buf []byte) SessionPacket {
	return SessionPacket{
		PacketHeader: NewPacketHeader(buf),
		SessionType:  buf[35],
		TrackID:      int8(buf[36]),
		GameMode:     buf[694],
	}
}
