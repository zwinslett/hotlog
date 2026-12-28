WITH best_lap AS (
  SELECT
  	l.sector_1_time AS best_lap_sector_1,
		l.sector_2_time AS best_lap_sector_2,
		l.sector_3_time AS best_lap_sector_3,
		l.lap_time AS actual_best_lap,
		l.recorded_datetime AS best_lap_date,
		tl.track_name,
    l.track_id
	FROM laps l
		JOIN track_lookup tl ON l.track_id = tl.track_id
	WHERE l.track_id = ?
	ORDER BY l.lap_time ASC
	LIMIT 1
		),
sector_bests AS (
	SELECT
		MIN(sector_1_time) AS all_time_sector_1,
		MIN(sector_2_time) AS all_time_sector_2,
		MIN(sector_3_time) AS all_time_sector_3,
		COUNT(*) AS total_laps
	FROM laps
	WHERE track_id = ?
		)
	SELECT
		sector_bests.all_time_sector_1,
		sector_bests.all_time_sector_2,
		sector_bests.all_time_sector_3,
		sector_bests.all_time_sector_1 + sector_bests.all_time_sector_2 + sector_bests.all_time_sector_3 AS theoretical_best_lap,
		best_lap.best_lap_sector_1,
		best_lap.best_lap_sector_2,
		best_lap.best_lap_sector_3,
		best_lap.actual_best_lap,
		best_lap.best_lap_date,
		best_lap.actual_best_lap - (sector_bests.all_time_sector_1 + sector_bests.all_time_sector_2 + sector_bests.all_time_sector_3) AS gap_to_theoretical,
		best_lap.track_name,
    best_lap.track_id,
		sector_bests.total_laps
	FROM best_lap, sector_bests

