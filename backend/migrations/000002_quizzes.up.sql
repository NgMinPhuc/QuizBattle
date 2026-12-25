CREATE TABLE quizzes (
  id         uuid PRIMARY KEY,
  owner_id   uuid NOT NULL REFERENCES users,
  title      varchar(120) NOT NULL CHECK (title <> ''),
  status     text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'ready')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);
-- "My quizzes": newest first, keyset pagination on (updated_at, id).
CREATE INDEX quizzes_owner_idx ON quizzes (owner_id, updated_at DESC, id DESC) WHERE deleted_at IS NULL;

CREATE TABLE questions (
  id             uuid PRIMARY KEY,
  quiz_id        uuid NOT NULL REFERENCES quizzes,
  position       smallint NOT NULL CHECK (position BETWEEN 1 AND 50),
  type           text NOT NULL CHECK (type IN ('single', 'true_false', 'multiple', 'text')),
  content        varchar(300) NOT NULL,
  time_limit_sec smallint NOT NULL DEFAULT 20 CHECK (time_limit_sec BETWEEN 5 AND 120),
  answer_config  jsonb,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  CHECK ((type = 'text') = (answer_config IS NOT NULL)),
  -- Deferrable so two questions can swap positions in one transaction.
  UNIQUE (quiz_id, position) DEFERRABLE INITIALLY IMMEDIATE
);

CREATE TABLE choices (
  id          uuid PRIMARY KEY,
  question_id uuid NOT NULL REFERENCES questions ON DELETE CASCADE,
  position    smallint NOT NULL CHECK (position BETWEEN 1 AND 4),
  content     varchar(200) NOT NULL,
  is_correct  boolean NOT NULL DEFAULT false,
  UNIQUE (question_id, position) DEFERRABLE INITIALLY IMMEDIATE
);
