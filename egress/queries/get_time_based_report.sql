SELECT tl.track_name, l.lap_time, l.sector_1_time, l.sector_2_time, l.sector_3_time, l.recorded_datetime, l.track_id FROM laps l
JOIN track_lookup tl ON l.track_id = tl.track_id 
WHERE l.recorded_datetime >= UNIXEPOCH('now', '-' || ? || ' days')
ORDER BY l.recorded_datetime DESC 
