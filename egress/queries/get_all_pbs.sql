SELECT tl.track_name, MIN(l.lap_time ) , l.sector_1_time, l.sector_2_time, l.sector_3_time, l.recorded_datetime, l.track_id
FROM laps l
JOIN track_lookup tl ON tl.track_id = l.track_id 
GROUP BY l.track_id 
