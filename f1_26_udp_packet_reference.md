# F1 26 (F1 25: 2026 Season Pack) UDP Telemetry — Complete Packet Reference

Source: official EA UDP spec, format `2026`. All values little-endian, tightly packed (no padding).
All byte offsets below are computed and verified against the spec's documented packet sizes — every packet total matches exactly.

Wheel-order arrays (`[4]`) are always **RL, RR, FL, FR** unless noted otherwise.

## Packet ID Index

| ID | Packet | Rate | Total Size |
|---|---|---|---|
| 0 | Motion | menu rate | 1325 |
| 1 | Session | 2 Hz | 926 |
| 2 | Lap Data | menu rate | 1399 |
| 3 | Event | on event | 45 |
| 4 | Participants | 0.2 Hz | 1470 |
| 5 | Car Setups | 2 Hz | 1233 |
| 6 | Car Telemetry | menu rate | 1448 |
| 7 | Car Status | menu rate | 1445 |
| 8 | Final Classification | once, end of race | 1134 |
| 9 | Lobby Info | 2 Hz (lobby only) | 1062 |
| 10 | Car Damage | 10 Hz | 1133 |
| 11 | Session History | 20 Hz, cycled per car | 1460 |
| 12 | Tyre Sets | 20 Hz, cycled per car | 231 |
| 13 | Motion Ex | menu rate | 273 |
| 14 | Time Trial | 1 Hz | 104 |
| 15 | Lap Positions | 1 Hz | 1231 |
| 16 | Car Telemetry 2 | menu rate | 269 |

All packet-level structs (`PacketXxxData`) start with the same 29-byte header at offset 0. Per-car/per-entity data always begins at offset 29 (or 30/32 where a small scalar field is inserted before the array — noted per packet below).

---

### PacketHeader — 29 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_packetFormat` | u16 | 1 | 2 |
| 2 | `m_gameYear` | u8 | 1 | 1 |
| 3 | `m_gameMajorVersion` | u8 | 1 | 1 |
| 4 | `m_gameMinorVersion` | u8 | 1 | 1 |
| 5 | `m_packetVersion` | u8 | 1 | 1 |
| 6 | `m_packetId` | u8 | 1 | 1 |
| 7 | `m_sessionUID` | u64 | 1 | 8 |
| 15 | `m_sessionTime` | float | 1 | 4 |
| 19 | `m_frameIdentifier` | u32 | 1 | 4 |
| 23 | `m_overallFrameIdentifier` | u32 | 1 | 4 |
| 27 | `m_playerCarIndex` | u8 | 1 | 1 |
| 28 | `m_secondaryPlayerCarIndex` | u8 | 1 | 1 |

### CarMotionData (per car) — 54 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_worldPositionX` | float | 1 | 4 |
| 4 | `m_worldPositionY` | float | 1 | 4 |
| 8 | `m_worldPositionZ` | float | 1 | 4 |
| 12 | `m_worldVelocityX` | float | 1 | 4 |
| 16 | `m_worldVelocityY` | float | 1 | 4 |
| 20 | `m_worldVelocityZ` | float | 1 | 4 |
| 24 | `m_worldForwardDirX` | i16 | 1 | 2 |
| 26 | `m_worldForwardDirY` | i16 | 1 | 2 |
| 28 | `m_worldForwardDirZ` | i16 | 1 | 2 |
| 30 | `m_worldRightDirX` | i16 | 1 | 2 |
| 32 | `m_worldRightDirY` | i16 | 1 | 2 |
| 34 | `m_worldRightDirZ` | i16 | 1 | 2 |
| 36 | `m_gForceLateral` | i16 | 1 | 2 |
| 38 | `m_gForceLongitudinal` | i16 | 1 | 2 |
| 40 | `m_gForceVertical` | i16 | 1 | 2 |
| 42 | `m_yaw` | float | 1 | 4 |
| 46 | `m_pitch` | float | 1 | 4 |
| 50 | `m_roll` | float | 1 | 4 |

### PacketMotionData (id 0) — 1325 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_carMotionData` | CarMotionData | [24] | 1296 |

### PacketSessionData (id 1) — header + body — 897 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 29 | `m_weather` | u8 | 1 | 1 |
| 30 | `m_trackTemperature` | i8 | 1 | 1 |
| 31 | `m_airTemperature` | i8 | 1 | 1 |
| 32 | `m_totalLaps` | u8 | 1 | 1 |
| 33 | `m_trackLength` | u16 | 1 | 2 |
| 35 | `m_sessionType` | u8 | 1 | 1 |
| 36 | `m_trackId` | i8 | 1 | 1 |
| 37 | `m_formula` | u8 | 1 | 1 |
| 38 | `m_sessionTimeLeft` | u16 | 1 | 2 |
| 40 | `m_sessionDuration` | u16 | 1 | 2 |
| 42 | `m_pitSpeedLimit` | u8 | 1 | 1 |
| 43 | `m_gamePaused` | u8 | 1 | 1 |
| 44 | `m_isSpectating` | u8 | 1 | 1 |
| 45 | `m_spectatorCarIndex` | u8 | 1 | 1 |
| 46 | `m_sliProNativeSupport` | u8 | 1 | 1 |
| 47 | `m_numMarshalZones` | u8 | 1 | 1 |
| 48 | `m_marshalZones[21] (MarshalZone: float+i8=5B)` | u8 | [105] | 105 |
| 153 | `m_safetyCarStatus` | u8 | 1 | 1 |
| 154 | `m_networkGame` | u8 | 1 | 1 |
| 155 | `m_numWeatherForecastSamples` | u8 | 1 | 1 |
| 156 | `m_weatherForecastSamples[64] (WeatherForecastSample=8B)` | u8 | [512] | 512 |
| 668 | `m_forecastAccuracy` | u8 | 1 | 1 |
| 669 | `m_aiDifficulty` | u8 | 1 | 1 |
| 670 | `m_seasonLinkIdentifier` | u32 | 1 | 4 |
| 674 | `m_weekendLinkIdentifier` | u32 | 1 | 4 |
| 678 | `m_sessionLinkIdentifier` | u32 | 1 | 4 |
| 682 | `m_pitStopWindowIdealLap` | u8 | 1 | 1 |
| 683 | `m_pitStopWindowLatestLap` | u8 | 1 | 1 |
| 684 | `m_pitStopRejoinPosition` | u8 | 1 | 1 |
| 685 | `m_steeringAssist` | u8 | 1 | 1 |
| 686 | `m_brakingAssist` | u8 | 1 | 1 |
| 687 | `m_gearboxAssist` | u8 | 1 | 1 |
| 688 | `m_pitAssist` | u8 | 1 | 1 |
| 689 | `m_pitReleaseAssist` | u8 | 1 | 1 |
| 690 | `m_ERSAssist` | u8 | 1 | 1 |
| 691 | `m_DRSAssist` | u8 | 1 | 1 |
| 692 | `m_dynamicRacingLine` | u8 | 1 | 1 |
| 693 | `m_dynamicRacingLineType` | u8 | 1 | 1 |
| 694 | `m_gameMode` | u8 | 1 | 1 |
| 695 | `m_ruleSet` | u8 | 1 | 1 |
| 696 | `m_timeOfDay` | u32 | 1 | 4 |
| 700 | `m_sessionLength` | u8 | 1 | 1 |
| 701 | `m_speedUnitsLeadPlayer` | u8 | 1 | 1 |
| 702 | `m_temperatureUnitsLeadPlayer` | u8 | 1 | 1 |
| 703 | `m_speedUnitsSecondaryPlayer` | u8 | 1 | 1 |
| 704 | `m_temperatureUnitsSecondaryPlayer` | u8 | 1 | 1 |
| 705 | `m_numSafetyCarPeriods` | u8 | 1 | 1 |
| 706 | `m_numVirtualSafetyCarPeriods` | u8 | 1 | 1 |
| 707 | `m_numRedFlagPeriods` | u8 | 1 | 1 |
| 708 | `m_equalCarPerformance` | u8 | 1 | 1 |
| 709 | `m_recoveryMode` | u8 | 1 | 1 |
| 710 | `m_flashbackLimit` | u8 | 1 | 1 |
| 711 | `m_surfaceType` | u8 | 1 | 1 |
| 712 | `m_lowFuelMode` | u8 | 1 | 1 |
| 713 | `m_raceStarts` | u8 | 1 | 1 |
| 714 | `m_tyreTemperature` | u8 | 1 | 1 |
| 715 | `m_pitLaneTyreSim` | u8 | 1 | 1 |
| 716 | `m_carDamage` | u8 | 1 | 1 |
| 717 | `m_carDamageRate` | u8 | 1 | 1 |
| 718 | `m_collisions` | u8 | 1 | 1 |
| 719 | `m_collisionsOffForFirstLapOnly` | u8 | 1 | 1 |
| 720 | `m_mpUnsafePitRelease` | u8 | 1 | 1 |
| 721 | `m_mpOffForGriefing` | u8 | 1 | 1 |
| 722 | `m_cornerCuttingStringency` | u8 | 1 | 1 |
| 723 | `m_parcFermeRules` | u8 | 1 | 1 |
| 724 | `m_pitStopExperience` | u8 | 1 | 1 |
| 725 | `m_safetyCar` | u8 | 1 | 1 |
| 726 | `m_safetyCarExperience` | u8 | 1 | 1 |
| 727 | `m_formationLap` | u8 | 1 | 1 |
| 728 | `m_formationLapExperience` | u8 | 1 | 1 |
| 729 | `m_redFlags` | u8 | 1 | 1 |
| 730 | `m_affectsLicenceLevelSolo` | u8 | 1 | 1 |
| 731 | `m_affectsLicenceLevelMP` | u8 | 1 | 1 |
| 732 | `m_numSessionsInWeekend` | u8 | 1 | 1 |
| 733 | `m_weekendStructure` | u8 | [12] | 12 |
| 745 | `m_sector2LapDistanceStart` | float | 1 | 4 |
| 749 | `m_sector3LapDistanceStart` | float | 1 | 4 |
| 753 | `m_activeAeroTrackStatus` | u8 | 1 | 1 |
| 754 | `m_numActiveAeroZonesFull` | u8 | 1 | 1 |
| 755 | `m_activeAeroZonesFull[8] (ActiveAeroZone=8B)` | u8 | [64] | 64 |
| 819 | `m_numActiveAeroZonesPartial` | u8 | 1 | 1 |
| 820 | `m_activeAeroZonesPartial[8] (ActiveAeroZone=8B)` | u8 | [64] | 64 |
| 884 | `m_numDRSZones` | u8 | 1 | 1 |
| 885 | `m_drsZones[4] (DRSZone=8B)` | u8 | [32] | 32 |
| 917 | `m_startReactionTime` | float | 1 | 4 |
| 921 | `m_antiLockBrakesAssist` | u8 | 1 | 1 |
| 922 | `m_tractionControlAssist` | u8 | 1 | 1 |
| 923 | `m_dynamicRacingLineHiVis` | u8 | 1 | 1 |
| 924 | `m_dynamicRacingLineColourBlind` | u8 | 1 | 1 |
| 925 | `m_recurringRewindPrompt` | u8 | 1 | 1 |

### LapData (per car) — 57 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_lastLapTimeInMS` | u32 | 1 | 4 |
| 4 | `m_currentLapTimeInMS` | u32 | 1 | 4 |
| 8 | `m_sector1TimeMSPart` | u16 | 1 | 2 |
| 10 | `m_sector1TimeMinutesPart` | u8 | 1 | 1 |
| 11 | `m_sector2TimeMSPart` | u16 | 1 | 2 |
| 13 | `m_sector2TimeMinutesPart` | u8 | 1 | 1 |
| 14 | `m_deltaToCarInFrontMSPart` | u16 | 1 | 2 |
| 16 | `m_deltaToCarInFrontMinutesPart` | u8 | 1 | 1 |
| 17 | `m_deltaToRaceLeaderMSPart` | u16 | 1 | 2 |
| 19 | `m_deltaToRaceLeaderMinutesPart` | u8 | 1 | 1 |
| 20 | `m_lapDistance` | float | 1 | 4 |
| 24 | `m_totalDistance` | float | 1 | 4 |
| 28 | `m_safetyCarDelta` | float | 1 | 4 |
| 32 | `m_carPosition` | u8 | 1 | 1 |
| 33 | `m_currentLapNum` | u8 | 1 | 1 |
| 34 | `m_pitStatus` | u8 | 1 | 1 |
| 35 | `m_numPitStops` | u8 | 1 | 1 |
| 36 | `m_sector` | u8 | 1 | 1 |
| 37 | `m_currentLapInvalid` | u8 | 1 | 1 |
| 38 | `m_penalties` | u8 | 1 | 1 |
| 39 | `m_totalWarnings` | u8 | 1 | 1 |
| 40 | `m_cornerCuttingWarnings` | u8 | 1 | 1 |
| 41 | `m_numUnservedDriveThroughPens` | u8 | 1 | 1 |
| 42 | `m_numUnservedStopGoPens` | u8 | 1 | 1 |
| 43 | `m_gridPosition` | u8 | 1 | 1 |
| 44 | `m_driverStatus` | u8 | 1 | 1 |
| 45 | `m_resultStatus` | u8 | 1 | 1 |
| 46 | `m_pitLaneTimerActive` | u8 | 1 | 1 |
| 47 | `m_pitLaneTimeInLaneInMS` | u16 | 1 | 2 |
| 49 | `m_pitStopTimerInMS` | u16 | 1 | 2 |
| 51 | `m_pitStopShouldServePen` | u8 | 1 | 1 |
| 52 | `m_speedTrapFastestSpeed` | float | 1 | 4 |
| 56 | `m_speedTrapFastestLap` | u8 | 1 | 1 |

### PacketLapData (id 2) — 1399 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_lapData` | LapData | [24] | 1368 |
| 1397 | `m_timeTrialPBCarIdx` | u8 | 1 | 1 |
| 1398 | `m_timeTrialRivalCarIdx` | u8 | 1 | 1 |

### PacketEventData (id 3) — 45 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_eventStringCode` | char | [4] | 4 |
| 33 | `m_eventDetails` | union EventDataDetails | 1 | 12 |

Union size = largest variant (SpeedTrap: vehicleIdx u8 + speed float + isOverallFastestInSession u8 + isDriverFastestInSession u8 + fastestVehicleIdxInSession u8 + fastestSpeedInSession float = 12 bytes). Interpret the 12 bytes at offset 33 differently depending on `m_eventStringCode`.

### ParticipantData (per car) — 60 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_aiControlled` | u8 | 1 | 1 |
| 1 | `m_driverId` | u16 | 1 | 2 |
| 3 | `m_networkId` | u16 | 1 | 2 |
| 5 | `m_teamId` | u16 | 1 | 2 |
| 7 | `m_myTeam` | u8 | 1 | 1 |
| 8 | `m_raceNumber` | u8 | 1 | 1 |
| 9 | `m_nationality` | u8 | 1 | 1 |
| 10 | `m_name` | char | [32] | 32 |
| 42 | `m_yourTelemetry` | u8 | 1 | 1 |
| 43 | `m_showOnlineNames` | u8 | 1 | 1 |
| 44 | `m_techLevel` | u16 | 1 | 2 |
| 46 | `m_platform` | u8 | 1 | 1 |
| 47 | `m_numColours` | u8 | 1 | 1 |
| 48 | `m_liveryColours[4] (LiveryColour=3B)` | u8 | [12] | 12 |

### PacketParticipantsData (id 4) — 1470 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_numActiveCars` | u8 | 1 | 1 |
| 30 | `m_participants` | ParticipantData | [24] | 1440 |

### CarSetupData (per car) — 50 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_frontWing` | u8 | 1 | 1 |
| 1 | `m_rearWing` | u8 | 1 | 1 |
| 2 | `m_onThrottle` | u8 | 1 | 1 |
| 3 | `m_offThrottle` | u8 | 1 | 1 |
| 4 | `m_frontCamber` | float | 1 | 4 |
| 8 | `m_rearCamber` | float | 1 | 4 |
| 12 | `m_frontToe` | float | 1 | 4 |
| 16 | `m_rearToe` | float | 1 | 4 |
| 20 | `m_frontSuspension` | u8 | 1 | 1 |
| 21 | `m_rearSuspension` | u8 | 1 | 1 |
| 22 | `m_frontAntiRollBar` | u8 | 1 | 1 |
| 23 | `m_rearAntiRollBar` | u8 | 1 | 1 |
| 24 | `m_frontSuspensionHeight` | u8 | 1 | 1 |
| 25 | `m_rearSuspensionHeight` | u8 | 1 | 1 |
| 26 | `m_brakePressure` | u8 | 1 | 1 |
| 27 | `m_brakeBias` | u8 | 1 | 1 |
| 28 | `m_engineBraking` | u8 | 1 | 1 |
| 29 | `m_rearLeftTyrePressure` | float | 1 | 4 |
| 33 | `m_rearRightTyrePressure` | float | 1 | 4 |
| 37 | `m_frontLeftTyrePressure` | float | 1 | 4 |
| 41 | `m_frontRightTyrePressure` | float | 1 | 4 |
| 45 | `m_ballast` | u8 | 1 | 1 |
| 46 | `m_fuelLoad` | float | 1 | 4 |

### PacketCarSetupData (id 5) — 1233 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_carSetupData` | CarSetupData | [24] | 1200 |
| 1229 | `m_nextFrontWingValue` | float | 1 | 4 |

### CarTelemetryData (per car) — 59 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_speed` | u16 | 1 | 2 |
| 2 | `m_throttle` | float | 1 | 4 |
| 6 | `m_steer` | float | 1 | 4 |
| 10 | `m_brake` | float | 1 | 4 |
| 14 | `m_clutch` | u8 | 1 | 1 |
| 15 | `m_gear` | i8 | 1 | 1 |
| 16 | `m_engineRPM` | u16 | 1 | 2 |
| 18 | `m_drs` | u8 | 1 | 1 |
| 19 | `m_revLightsPercent` | u8 | 1 | 1 |
| 20 | `m_revLightsBitValue` | u16 | 1 | 2 |
| 22 | `m_brakesTemperature` | u16 | [4] | 8 |
| 30 | `m_tyresSurfaceTemperature` | u8 | [4] | 4 |
| 34 | `m_tyresInnerTemperature` | u8 | [4] | 4 |
| 38 | `m_engineTemperature` | u8 | 1 | 1 |
| 39 | `m_tyresPressure` | float | [4] | 16 |
| 55 | `m_surfaceType` | u8 | [4] | 4 |

### PacketCarTelemetryData (id 6) — 1448 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_carTelemetryData` | CarTelemetryData | [24] | 1416 |
| 1445 | `m_mfdPanelIndex` | u8 | 1 | 1 |
| 1446 | `m_mfdPanelIndexSecondaryPlayer` | u8 | 1 | 1 |
| 1447 | `m_suggestedGear` | i8 | 1 | 1 |

### CarStatusData (per car) — 59 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_tractionControl` | u8 | 1 | 1 |
| 1 | `m_antiLockBrakes` | u8 | 1 | 1 |
| 2 | `m_fuelMix` | u8 | 1 | 1 |
| 3 | `m_frontBrakeBias` | u8 | 1 | 1 |
| 4 | `m_pitLimiterStatus` | u8 | 1 | 1 |
| 5 | `m_fuelInTank` | float | 1 | 4 |
| 9 | `m_fuelCapacity` | float | 1 | 4 |
| 13 | `m_fuelRemainingLaps` | float | 1 | 4 |
| 17 | `m_maxRPM` | u16 | 1 | 2 |
| 19 | `m_idleRPM` | u16 | 1 | 2 |
| 21 | `m_maxGears` | u8 | 1 | 1 |
| 22 | `m_drsAllowed` | u8 | 1 | 1 |
| 23 | `m_drsActivationDistance` | u16 | 1 | 2 |
| 25 | `m_actualTyreCompound` | u8 | 1 | 1 |
| 26 | `m_visualTyreCompound` | u8 | 1 | 1 |
| 27 | `m_tyresAgeLaps` | u8 | 1 | 1 |
| 28 | `m_vehicleFIAFlags` | i8 | 1 | 1 |
| 29 | `m_enginePowerICE` | float | 1 | 4 |
| 33 | `m_enginePowerMGUK` | float | 1 | 4 |
| 37 | `m_ersStoreEnergy` | float | 1 | 4 |
| 41 | `m_ersDeployMode` | u8 | 1 | 1 |
| 42 | `m_ersHarvestedThisLapMGUK` | float | 1 | 4 |
| 46 | `m_ersHarvestedThisLapMGUH` | float | 1 | 4 |
| 50 | `m_ersHarvestLimitPerLap` | float | 1 | 4 |
| 54 | `m_ersDeployedThisLap` | float | 1 | 4 |
| 58 | `m_networkPaused` | u8 | 1 | 1 |

### PacketCarStatusData (id 7) — 1445 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_carStatusData` | CarStatusData | [24] | 1416 |

### FinalClassificationData (per car) — 46 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_position` | u8 | 1 | 1 |
| 1 | `m_numLaps` | u8 | 1 | 1 |
| 2 | `m_gridPosition` | u8 | 1 | 1 |
| 3 | `m_points` | u8 | 1 | 1 |
| 4 | `m_numPitStops` | u8 | 1 | 1 |
| 5 | `m_resultStatus` | u8 | 1 | 1 |
| 6 | `m_resultReason` | u8 | 1 | 1 |
| 7 | `m_bestLapTimeInMS` | u32 | 1 | 4 |
| 11 | `m_totalRaceTime` | double | 1 | 8 |
| 19 | `m_penaltiesTime` | u8 | 1 | 1 |
| 20 | `m_numPenalties` | u8 | 1 | 1 |
| 21 | `m_numTyreStints` | u8 | 1 | 1 |
| 22 | `m_tyreStintsActual` | u8 | [8] | 8 |
| 30 | `m_tyreStintsVisual` | u8 | [8] | 8 |
| 38 | `m_tyreStintsEndLaps` | u8 | [8] | 8 |

### PacketFinalClassificationData (id 8) — 1134 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_numCars` | u8 | 1 | 1 |
| 30 | `m_classificationData` | FinalClassificationData | [24] | 1104 |

### LobbyInfoData (per car) — 43 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_aiControlled` | u8 | 1 | 1 |
| 1 | `m_teamId` | u16 | 1 | 2 |
| 3 | `m_nationality` | u8 | 1 | 1 |
| 4 | `m_platform` | u8 | 1 | 1 |
| 5 | `m_name` | char | [32] | 32 |
| 37 | `m_carNumber` | u8 | 1 | 1 |
| 38 | `m_yourTelemetry` | u8 | 1 | 1 |
| 39 | `m_showOnlineNames` | u8 | 1 | 1 |
| 40 | `m_techLevel` | u16 | 1 | 2 |
| 42 | `m_readyStatus` | u8 | 1 | 1 |

### PacketLobbyInfoData (id 9) — 1062 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_numPlayers` | u8 | 1 | 1 |
| 30 | `m_lobbyPlayers` | LobbyInfoData | [24] | 1032 |

### CarDamageData (per car) — 46 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_tyresWear` | float | [4] | 16 |
| 16 | `m_tyresDamage` | u8 | [4] | 4 |
| 20 | `m_brakesDamage` | u8 | [4] | 4 |
| 24 | `m_tyreBlisters` | u8 | [4] | 4 |
| 28 | `m_frontLeftWingDamage` | u8 | 1 | 1 |
| 29 | `m_frontRightWingDamage` | u8 | 1 | 1 |
| 30 | `m_rearWingDamage` | u8 | 1 | 1 |
| 31 | `m_floorDamage` | u8 | 1 | 1 |
| 32 | `m_diffuserDamage` | u8 | 1 | 1 |
| 33 | `m_sidepodDamage` | u8 | 1 | 1 |
| 34 | `m_drsFault` | u8 | 1 | 1 |
| 35 | `m_ersFault` | u8 | 1 | 1 |
| 36 | `m_gearBoxDamage` | u8 | 1 | 1 |
| 37 | `m_engineDamage` | u8 | 1 | 1 |
| 38 | `m_engineMGUHWear` | u8 | 1 | 1 |
| 39 | `m_engineESWear` | u8 | 1 | 1 |
| 40 | `m_engineCEWear` | u8 | 1 | 1 |
| 41 | `m_engineICEWear` | u8 | 1 | 1 |
| 42 | `m_engineMGUKWear` | u8 | 1 | 1 |
| 43 | `m_engineTCWear` | u8 | 1 | 1 |
| 44 | `m_engineBlown` | u8 | 1 | 1 |
| 45 | `m_engineSeized` | u8 | 1 | 1 |

### PacketCarDamageData (id 10) — 1133 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_carDamageData` | CarDamageData | [24] | 1104 |

### LapHistoryData (per lap) — 14 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_lapTimeInMS` | u32 | 1 | 4 |
| 4 | `m_sector1TimeMSPart` | u16 | 1 | 2 |
| 6 | `m_sector1TimeMinutesPart` | u8 | 1 | 1 |
| 7 | `m_sector2TimeMSPart` | u16 | 1 | 2 |
| 9 | `m_sector2TimeMinutesPart` | u8 | 1 | 1 |
| 10 | `m_sector3TimeMSPart` | u16 | 1 | 2 |
| 12 | `m_sector3TimeMinutesPart` | u8 | 1 | 1 |
| 13 | `m_lapValidBitFlags` | u8 | 1 | 1 |

### TyreStintHistoryData (per stint) — 3 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_endLap` | u8 | 1 | 1 |
| 1 | `m_tyreActualCompound` | u8 | 1 | 1 |
| 2 | `m_tyreVisualCompound` | u8 | 1 | 1 |

### PacketSessionHistoryData (id 11) — 1460 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_carIdx` | u8 | 1 | 1 |
| 30 | `m_numLaps` | u8 | 1 | 1 |
| 31 | `m_numTyreStints` | u8 | 1 | 1 |
| 32 | `m_bestLapTimeLapNum` | u8 | 1 | 1 |
| 33 | `m_bestSector1LapNum` | u8 | 1 | 1 |
| 34 | `m_bestSector2LapNum` | u8 | 1 | 1 |
| 35 | `m_bestSector3LapNum` | u8 | 1 | 1 |
| 36 | `m_lapHistoryData` | LapHistoryData | [100] | 1400 |
| 1436 | `m_tyreStintsHistoryData` | TyreStintHistoryData | [8] | 24 |

Note: this packet is sent 20/s but **cycled one car at a time** — `m_carIdx` tells you which car this instance describes.

### TyreSetData (per set) — 10 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_actualTyreCompound` | u8 | 1 | 1 |
| 1 | `m_visualTyreCompound` | u8 | 1 | 1 |
| 2 | `m_wear` | u8 | 1 | 1 |
| 3 | `m_available` | u8 | 1 | 1 |
| 4 | `m_recommendedSession` | u8 | 1 | 1 |
| 5 | `m_lifeSpan` | u8 | 1 | 1 |
| 6 | `m_usableLife` | u8 | 1 | 1 |
| 7 | `m_lapDeltaTime` | i16 | 1 | 2 |
| 9 | `m_fitted` | u8 | 1 | 1 |

### PacketTyreSetsData (id 12) — 231 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_carIdx` | u8 | 1 | 1 |
| 30 | `m_tyreSetData` | TyreSetData | [20] | 200 |
| 230 | `m_fittedIdx` | u8 | 1 | 1 |

20 = 13 slick compounds + 7 wet-weather sets. Also cycled per car like Session History.

### PacketMotionExData body (id 13) — player car only, no per-car array — 244 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 29 | `m_suspensionPosition` | float | [4] | 16 |
| 45 | `m_suspensionVelocity` | float | [4] | 16 |
| 61 | `m_suspensionAcceleration` | float | [4] | 16 |
| 77 | `m_wheelSpeed` | float | [4] | 16 |
| 93 | `m_wheelSlipRatio` | float | [4] | 16 |
| 109 | `m_wheelSlipAngle` | float | [4] | 16 |
| 125 | `m_wheelLatForce` | float | [4] | 16 |
| 141 | `m_wheelLongForce` | float | [4] | 16 |
| 157 | `m_heightOfCOGAboveGround` | float | 1 | 4 |
| 161 | `m_localVelocityX` | float | 1 | 4 |
| 165 | `m_localVelocityY` | float | 1 | 4 |
| 169 | `m_localVelocityZ` | float | 1 | 4 |
| 173 | `m_angularVelocityX` | float | 1 | 4 |
| 177 | `m_angularVelocityY` | float | 1 | 4 |
| 181 | `m_angularVelocityZ` | float | 1 | 4 |
| 185 | `m_angularAccelerationX` | float | 1 | 4 |
| 189 | `m_angularAccelerationY` | float | 1 | 4 |
| 193 | `m_angularAccelerationZ` | float | 1 | 4 |
| 197 | `m_frontWheelsAngle` | float | 1 | 4 |
| 201 | `m_wheelVertForce` | float | [4] | 16 |
| 217 | `m_frontAeroHeight` | float | 1 | 4 |
| 221 | `m_rearAeroHeight` | float | 1 | 4 |
| 225 | `m_frontRollAngle` | float | 1 | 4 |
| 229 | `m_rearRollAngle` | float | 1 | 4 |
| 233 | `m_chassisYaw` | float | 1 | 4 |
| 237 | `m_chassisPitch` | float | 1 | 4 |
| 241 | `m_wheelCamber` | float | [4] | 16 |
| 257 | `m_wheelCamberGain` | float | [4] | 16 |

### TimeTrialDataSet — 25 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_carIdx` | u8 | 1 | 1 |
| 1 | `m_teamId` | u16 | 1 | 2 |
| 3 | `m_lapTimeInMS` | u32 | 1 | 4 |
| 7 | `m_sector1TimeInMS` | u32 | 1 | 4 |
| 11 | `m_sector2TimeInMS` | u32 | 1 | 4 |
| 15 | `m_sector3TimeInMS` | u32 | 1 | 4 |
| 19 | `m_tractionControl` | u8 | 1 | 1 |
| 20 | `m_gearboxAssist` | u8 | 1 | 1 |
| 21 | `m_antiLockBrakes` | u8 | 1 | 1 |
| 22 | `m_equalCarPerformance` | u8 | 1 | 1 |
| 23 | `m_customSetup` | u8 | 1 | 1 |
| 24 | `m_valid` | u8 | 1 | 1 |

### PacketTimeTrialData (id 14) — 104 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_playerSessionBestDataSet` | TimeTrialDataSet | 1 | 25 |
| 54 | `m_personalBestDataSet` | TimeTrialDataSet | 1 | 25 |
| 79 | `m_rivalDataSet` | TimeTrialDataSet | 1 | 25 |

### PacketLapPositionsData (id 15) — 1231 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_numLaps` | u8 | 1 | 1 |
| 30 | `m_lapStart` | u8 | 1 | 1 |
| 31 | `m_positionForVehicleIdx` | u8 | [50][24] | 1200 |

2D array: 50 laps × 24 cars, position (0 = no record for that lap/car).

### CarTelemetry2Data (per car) — 10 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_activeAeroMode` | u8 | 1 | 1 |
| 1 | `m_activeAeroAvailable` | u8 | 1 | 1 |
| 2 | `m_activeAeroActivationDistance` | u16 | 1 | 2 |
| 4 | `m_overtakeAvailable` | u8 | 1 | 1 |
| 5 | `m_overtakeActive` | u8 | 1 | 1 |
| 6 | `m_overtakeActivationDistance` | u16 | 1 | 2 |
| 8 | `m_2026Regulations` | u8 | 1 | 1 |
| 9 | `m_drivingWrongWay` | u8 | 1 | 1 |

### PacketCarTelemetry2Data (id 16) — 269 bytes
| Offset | Field | Type | Count | Size |
|---|---|---|---|---|
| 0 | `m_header` | PacketHeader | 1 | 29 |
| 29 | `m_carTelemetry2Data` | CarTelemetry2Data | [24] | 240 |


---

## Go decoding notes

- `float` in the spec = Go `float32`. `double` = Go `float64`. Getting this wrong misaligns every subsequent field in a `binary.Read`.
- Signed fields (`i8`, `i16`) must map to Go `int8`/`int16` — several fields (gear, suggested gear, FIA flags, marshal zone flag, tyre delta time) carry real negative/sentinel values.
- `char[N]` name fields are UTF-8, null-terminated, NOT necessarily using the full N bytes — trim at the first `0x00`.
- The `EventDataDetails` union in the Event packet (offset 33, 12 bytes) must be reinterpreted per `m_eventStringCode` — there's no field telling you which variant except the 4-char code itself.
- Session History (11) and Tyre Sets (12) are **cycled per car** — each UDP packet instance only describes one car's data (`m_carIdx` tells you which); you need ~24 packets to get a full field snapshot.
- Verify your struct sizes with `binary.Size()` against the "Total Size" column above before trusting a bulk `binary.Read` — a single wrong field type/width silently misaligns everything after it.
