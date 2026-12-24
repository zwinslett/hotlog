INSERT INTO laps (
    session_id,
    track_id,
    lap_number,
    lap_time,
    sector_1_time,
    sector_2_time,
    sector_3_time
)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (session_id, lap_number) DO UPDATE SET
    lap_time = excluded.lap_time,
    sector_1_time = excluded.sector_1_time,
    sector_2_time = excluded.sector_2_time,
    sector_3_time = excluded.sector_3_time
WHERE
    lap_time != excluded.lap_time
    OR sector_1_time != excluded.sector_1_time
    OR sector_2_time != excluded.sector_2_time
    OR sector_3_time != excluded.sector_3_time;
