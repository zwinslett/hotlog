SELECT 
  l.lap_time, 
  l.sector_1_time, 
  l.sector_2_time, 
  l.sector_3_time, 
  l.recorded_datetime AS date,
  tl.track_name,
  l.track_id
FROM laps l
  JOIN track_lookup tl ON l.track_id = tl.track_id
WHERE l.track_id = ?
ORDER BY date DESC
