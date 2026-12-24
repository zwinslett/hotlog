CREATE TABLE IF NOT EXISTS track_lookup(
  track_id INTEGER PRIMARY KEY,
  track_name TEXT
);

INSERT OR IGNORE INTO track_lookup(track_id, track_name)
VALUES
  (0, 'Melbourne'),
  (2, 'Shanghai'),
  (3, 'Bahrain'),
  (4, 'Barcelona'),
  (5, 'Monaco'),
  (6, 'Montreal'),
  (7, 'Silverstone'),
  (9, 'Hungaroring'),
  (10, 'Spa'),
  (11, 'Monza'),
  (12, 'Singapore'),
  (13, 'Suzuka'),
  (14, 'Abu Dhabi'),
  (15, 'COTA'),
  (16, 'Interlagos'),
  (17, 'Red Bull Ring'),
  (19, 'Mexico'),
  (20, 'Baku'),
  (26, 'Zandvoort'),
  (27, 'Imola'),
  (29, 'Jeddah'),
  (30, 'Miami'),
  (31, 'Las Vegas'),
  (32, 'Qatar'),
  (39, 'Silverstone Reverse'),
  (40, 'Red Bull Ring Reverse'),
  (41, 'Zandvoort Reverse'),
  (42, 'Madrid');

CREATE TABLE IF NOT EXISTS laps(
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  session_id INTEGER NOT NULL,
  recorded_datetime INTEGER NOT NULL DEFAULT(unixepoch()),
  track_id INTEGER NOT NULL REFERENCES track_lookup(track_id),
  lap_number INTEGER NOT NULL,
  lap_time INTEGER NOT NULL,
  sector_1_time INTEGER NOT NULL,
  sector_2_time INTEGER NOT NULL,
  sector_3_time INTEGER NOT NULL,
  UNIQUE(session_id, lap_number)
);

CREATE VIEW IF NOT EXISTS laps_formatted AS
SELECT
    l.id,
    l.session_id,
    l.lap_number,
    printf('%d:%06.3f', l.lap_time / 60000, (l.lap_time % 60000) / 1000.0) AS formatted_lap_time,
    printf('%d:%06.3f', l.sector_1_time / 60000, (l.sector_1_time % 60000) / 1000.0) AS formatted_sector_1,
    printf('%d:%06.3f', l.sector_2_time / 60000, (l.sector_2_time % 60000) / 1000.0) AS formatted_sector_2,
    printf('%d:%06.3f', l.sector_3_time / 60000, (l.sector_3_time % 60000) / 1000.0) AS formatted_sector_3,
    tl.track_name AS track,
    datetime(l.recorded_datetime, 'unixepoch', 'localtime') AS recorded
FROM laps l
JOIN track_lookup tl
    ON tl.track_id = l.track_id
ORDER BY l.session_id, l.lap_number;


