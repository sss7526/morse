-- Progress. A course's level is stored. Its order comes from the code, and its
-- window, characters' results and accuracy are queries over the answers.

CREATE TABLE course (
  id INTEGER PRIMARY KEY,
  skill TEXT NOT NULL,
  material TEXT NOT NULL,
  -- 0 in a course outside the Koch progression.
  level INTEGER NOT NULL CHECK (level >= 0),
  UNIQUE (skill, material)
) STRICT;

-- One run of a course, from its first answer to its end.
CREATE TABLE sitting (
  id INTEGER PRIMARY KEY,
  course INTEGER NOT NULL REFERENCES course ON DELETE CASCADE,
  -- RFC 3339, in UTC.
  started TEXT NOT NULL,
  wpm REAL NOT NULL,
  fwpm REAL NOT NULL,
  -- The hiss's RMS level over the held tone's, and 0 outside the Listen skill.
  noise REAL NOT NULL CHECK (noise >= 0),
  -- NULL outside the Send skill.
  keyer TEXT
) STRICT;

-- One prompt and its answer, at the level the course had when it played.
-- Prosigns read as <AR>, and a keyed pattern no character has as #.
CREATE TABLE item (
  id INTEGER PRIMARY KEY,
  sitting INTEGER NOT NULL REFERENCES sitting ON DELETE CASCADE,
  sent TEXT NOT NULL,
  answered TEXT NOT NULL,
  -- From the sitting's start to the answer.
  elapsed_ms INTEGER NOT NULL CHECK (elapsed_ms >= 0)
) STRICT;

-- What the unlock rule counts: one row for a word, five for a group of five.
CREATE TABLE answer (
  id INTEGER PRIMARY KEY,
  item INTEGER NOT NULL REFERENCES item ON DELETE CASCADE,
  course INTEGER NOT NULL,
  level INTEGER NOT NULL,
  correct INTEGER NOT NULL CHECK (correct IN (0, 1))
) STRICT;

-- One row for each character sent, named as the screens show it: K or AR.
CREATE TABLE result (
  id INTEGER PRIMARY KEY,
  item INTEGER NOT NULL REFERENCES item ON DELETE CASCADE,
  course INTEGER NOT NULL,
  character TEXT NOT NULL,
  correct INTEGER NOT NULL CHECK (correct IN (0, 1)),
  -- The character answered in its place, named the same way, or # for an
  -- answer that is no character. NULL when it was right or missed.
  mistaken TEXT,
  -- NULL for a wrong answer, and in courses that time no characters.
  response_ms INTEGER CHECK (response_ms > 0)
) STRICT;

CREATE INDEX sitting_course ON sitting (course);
CREATE INDEX item_sitting ON item (sitting);
CREATE INDEX answer_item ON answer (item);
CREATE INDEX result_item ON result (item);
CREATE INDEX answer_window ON answer (course, level, id, correct);
CREATE INDEX result_character ON result (course, character, id, correct, response_ms);

-- What the Send drills learned of the learner's keying.

CREATE TABLE keyer (
  name TEXT PRIMARY KEY,
  -- NULL for a paddle, whose keyer times the dits.
  dit_ms REAL CHECK (dit_ms > 0)
) STRICT;

CREATE TABLE rhythm (
  keyer TEXT NOT NULL REFERENCES keyer ON DELETE CASCADE,
  part TEXT NOT NULL CHECK (part IN ('dah', 'inside_dit', 'inside_dah', 'between_dit', 'between_dah')),
  -- The geometric mean of the lengths, and the standard deviation of their
  -- natural logarithm.
  dits REAL NOT NULL CHECK (dits > 0),
  spread REAL NOT NULL CHECK (spread > 0),
  PRIMARY KEY (keyer, part)
) STRICT;

-- The learner's choices. A name with no row takes its default.

CREATE TABLE setting (
  name TEXT PRIMARY KEY,
  value ANY NOT NULL
) STRICT;

CREATE TABLE contact (
  position INTEGER PRIMARY KEY,
  callsign TEXT NOT NULL UNIQUE
) STRICT;

CREATE TABLE update_check (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  checked TEXT NOT NULL,
  latest TEXT NOT NULL
) STRICT;
