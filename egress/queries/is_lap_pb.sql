SELECT EXISTS (
	SELECT * FROM laps l 
	WHERE l.track_id = ? AND l.lap_time < ?
)	
