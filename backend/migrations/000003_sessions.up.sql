CREATE TABLE game_sessions (
  id             uuid PRIMARY KEY,
  quiz_id        uuid NOT NULL REFERENCES quizzes,
  host_id        uuid NOT NULL REFERENCES users,
  title          varchar(120) NOT NULL,
  mode           text NOT NULL CHECK (mode IN ('live', 'async')),
  status         text NOT NULL,
  pin            varchar(6) NOT NULL CHECK (pin ~ '^[0-9]{6}$'),
  class_label    varchar(50) CHECK (class_label <> ''),
  min_players    smallint NOT NULL DEFAULT 2 CHECK (min_players >= 1),
  max_players    smallint NOT NULL,
  max_spectators smallint NOT NULL CHECK (max_spectators >= 0),
  max_attempts   smallint NOT NULL DEFAULT 1 CHECK (max_attempts >= 1),
  start_at       timestamptz,
  closes_at      timestamptz,
  started_at     timestamptz,
  ended_at       timestamptz,
  cancel_reason  text CHECK (cancel_reason IN ('host', 'not_enough_players', 'server_down', 'state_lost')),
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CHECK (max_players >= min_players),
  CHECK (
    (mode = 'live' AND status IN ('lobby', 'running', 'finished', 'cancelled')
      AND start_at IS NOT NULL AND closes_at IS NULL AND max_attempts = 1)
    OR
    (mode = 'async' AND status IN ('open', 'finished', 'cancelled')
      AND closes_at IS NOT NULL AND max_spectators = 0)
  ),
  CHECK ((status = 'cancelled') = (cancel_reason IS NOT NULL)),
  CHECK ((status IN ('finished', 'cancelled')) = (ended_at IS NOT NULL))
);
-- A PIN is unique among sessions that have not ended, then becomes reusable.
CREATE UNIQUE INDEX game_sessions_active_pin_key ON game_sessions (pin) WHERE status IN ('lobby', 'running', 'open');
-- Sessions opened from a quiz. The class filter runs on these few rows.
CREATE INDEX game_sessions_quiz_idx ON game_sessions (quiz_id, created_at DESC);
-- Live sessions to reload when game-api starts.
CREATE INDEX game_sessions_live_active_idx ON game_sessions (start_at) WHERE status IN ('lobby', 'running');
-- Async sessions whose deadline has passed.
CREATE INDEX game_sessions_async_open_idx ON game_sessions (closes_at) WHERE status = 'open';

-- Copy of the questions taken when the session is created.
CREATE TABLE session_questions (
  id             uuid PRIMARY KEY,
  session_id     uuid NOT NULL REFERENCES game_sessions,
  position       smallint NOT NULL CHECK (position BETWEEN 1 AND 50),
  type           text NOT NULL CHECK (type IN ('single', 'true_false', 'multiple', 'text')),
  content        varchar(300) NOT NULL,
  time_limit_sec smallint NOT NULL CHECK (time_limit_sec BETWEEN 5 AND 120),
  -- [{"id", "content"}]. IDs are random UUIDv4: ordered IDs would reveal the authoring order.
  choices        jsonb NOT NULL DEFAULT '[]',
  -- Never select this for players while the question is open.
  answer_key     jsonb NOT NULL,
  UNIQUE (session_id, position),
  -- Target of the session_answers foreign key.
  UNIQUE (id, session_id),
  CHECK (NOT jsonb_path_exists(choices, '$[*].is_correct'))
);

CREATE TABLE session_members (
  session_id uuid NOT NULL REFERENCES game_sessions,
  user_id    uuid NOT NULL REFERENCES users,
  role       text NOT NULL CHECK (role IN ('player', 'spectator')),
  nickname   varchar(20) NOT NULL CHECK (nickname <> ''),
  joined_at  timestamptz NOT NULL DEFAULT now(),
  left_at    timestamptz,
  PRIMARY KEY (session_id, user_id),
  -- Target of the attempts foreign key.
  UNIQUE (session_id, user_id, role)
);
CREATE UNIQUE INDEX session_members_nickname_key ON session_members (session_id, lower(nickname));
CREATE INDEX session_members_user_idx ON session_members (user_id, joined_at DESC);

CREATE TABLE attempts (
  id            uuid PRIMARY KEY,
  session_id    uuid NOT NULL,
  user_id       uuid NOT NULL,
  -- Always 'player': the foreign key below then rejects spectators.
  member_role   text NOT NULL GENERATED ALWAYS AS ('player') STORED,
  attempt_no    smallint NOT NULL DEFAULT 1 CHECK (attempt_no >= 1),
  status        text NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress', 'ended')),
  end_reason    text CHECK (end_reason IN ('completed', 'left', 'session_closed', 'session_cancelled')),
  score         integer NOT NULL DEFAULT 0 CHECK (score >= 0),
  correct_count smallint NOT NULL DEFAULT 0 CHECK (correct_count >= 0),
  total_time_ms bigint NOT NULL DEFAULT 0 CHECK (total_time_ms >= 0),
  final_rank    smallint CHECK (final_rank >= 1),
  started_at    timestamptz NOT NULL DEFAULT now(),
  ended_at      timestamptz,
  FOREIGN KEY (session_id, user_id, member_role) REFERENCES session_members (session_id, user_id, role),
  UNIQUE (session_id, user_id, attempt_no),
  -- Target of the session_answers foreign key.
  UNIQUE (id, session_id),
  CHECK ((status = 'ended') = (ended_at IS NOT NULL)),
  CHECK ((status = 'ended') = (end_reason IS NOT NULL))
) WITH (fillfactor = 85); -- score changes on every answer; free space keeps those updates out of the indexes
CREATE UNIQUE INDEX attempts_one_open_key ON attempts (session_id, user_id) WHERE status = 'in_progress';
-- Only the best attempt gets a rank, so totals over ranked attempts never count a session twice.
CREATE UNIQUE INDEX attempts_one_ranked_key ON attempts (session_id, user_id) WHERE final_rank IS NOT NULL;
CREATE INDEX attempts_user_idx ON attempts (user_id, started_at DESC);

-- The largest table: only the primary key, everything is reached through the attempt.
CREATE TABLE session_answers (
  attempt_id  uuid NOT NULL,
  question_id uuid NOT NULL,
  session_id  uuid NOT NULL,
  opened_at   timestamptz NOT NULL,
  deadline_at timestamptz NOT NULL,
  answered_at timestamptz,
  choice_ids  uuid[],
  answer_text varchar(100),
  is_correct  boolean,
  response_ms integer CHECK (response_ms >= 0),
  points      integer NOT NULL DEFAULT 0,
  PRIMARY KEY (attempt_id, question_id),
  FOREIGN KEY (attempt_id, session_id) REFERENCES attempts (id, session_id),
  FOREIGN KEY (question_id, session_id) REFERENCES session_questions (id, session_id),
  CHECK (deadline_at > opened_at),
  CHECK (answered_at IS NOT NULL OR (choice_ids IS NULL AND answer_text IS NULL
    AND is_correct IS NULL AND response_ms IS NULL AND points = 0)),
  CHECK (answered_at IS NULL OR (num_nonnulls(choice_ids, answer_text) = 1
    AND is_correct IS NOT NULL AND response_ms IS NOT NULL))
);
