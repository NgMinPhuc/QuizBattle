-- Tries what the database must refuse, as the role game-api uses. Run by check-migrations.sh; leaves no data.
\set ON_ERROR_STOP 1
SET client_min_messages = warning;
BEGIN;

-- want: 'ok', the name of the constraint that must refuse, or 'denied' for a missing permission.
CREATE FUNCTION pg_temp.try(name text, want text, statement text) RETURNS void LANGUAGE plpgsql AS $$
DECLARE got text := 'ok'; changed bigint;
BEGIN
  BEGIN
    SET LOCAL ROLE quiz_app;
    EXECUTE statement;
    GET DIAGNOSTICS changed = ROW_COUNT;
    IF changed = 0 THEN got := 'no row changed'; END IF;
  EXCEPTION
    WHEN insufficient_privilege THEN got := 'denied';
    WHEN integrity_constraint_violation THEN GET STACKED DIAGNOSTICS got = CONSTRAINT_NAME;
  END;
  RESET ROLE;
  IF got IS DISTINCT FROM want THEN
    RAISE EXCEPTION 'constraint check "%": got %, want %', name, got, want;
  END IF;
  INSERT INTO passed VALUES (name);
END $$;
-- Short readable IDs: pg_temp.id(7) is 00000000-0000-0000-0000-000000000007.
CREATE FUNCTION pg_temp.id(n int) RETURNS uuid LANGUAGE sql AS $$ SELECT lpad(n::text, 32, '0')::uuid $$;
CREATE TEMP TABLE passed (name text);

-- Valid data: host 1, players 2 and 3, spectator 4, quiz 10, live session 20, a second session 21.
INSERT INTO users (id, username, email, password_hash)
  SELECT pg_temp.id(n), 'user' || n, 'user' || n || '@example.com', 'x' FROM generate_series(1, 4) n;
INSERT INTO quizzes (id, owner_id, title) VALUES (pg_temp.id(10), pg_temp.id(1), 'Quiz');
INSERT INTO game_sessions (id, quiz_id, host_id, title, mode, status, pin, max_players, max_spectators, start_at)
  SELECT pg_temp.id(n), pg_temp.id(10), pg_temp.id(1), 'Quiz', 'live', 'running', '0000' || n, 10, 10, now()
  FROM generate_series(20, 21) n;
INSERT INTO session_questions (id, session_id, position, type, content, time_limit_sec, answer_key)
  VALUES (pg_temp.id(30), pg_temp.id(20), 1, 'single', 'Q', 20, '{}'),
         (pg_temp.id(31), pg_temp.id(21), 1, 'single', 'Q', 20, '{}');
INSERT INTO session_members (session_id, user_id, role, nickname)
  VALUES (pg_temp.id(20), pg_temp.id(2), 'player', 'An'), (pg_temp.id(20), pg_temp.id(4), 'spectator', 'Xem');
INSERT INTO attempts (id, session_id, user_id) VALUES (pg_temp.id(40), pg_temp.id(20), pg_temp.id(2));

DO $do$
DECLARE
  answer text := $$INSERT INTO session_answers (attempt_id, question_id, session_id, opened_at, deadline_at,
    answered_at, choice_ids, is_correct, response_ms) VALUES (pg_temp.id(40), pg_temp.id(%s), pg_temp.id(%s),
    now(), now() + interval '20 s', now(), '{}', true, 5)$$;
  session text := $$INSERT INTO game_sessions (id, quiz_id, host_id, title, mode, status, pin, max_players,
    max_spectators, start_at, closes_at) VALUES (pg_temp.id(%s), pg_temp.id(10), pg_temp.id(1), 'Quiz', '%s', '%s', '%s',
    10, %s, %s, %s)$$;
  member text := $$INSERT INTO session_members (session_id, user_id, role, nickname)
    VALUES (pg_temp.id(%s), pg_temp.id(3), 'player', '%s')$$;
  t text;
BEGIN
  -- pg_temp belongs to the owner; the app role needs it only to build IDs here.
  EXECUTE format('GRANT USAGE ON SCHEMA %I TO quiz_app', pg_my_temp_schema()::regnamespace::text);

  -- Answers
  PERFORM pg_temp.try('first answer', 'ok', format(answer, 30, 20));
  PERFORM pg_temp.try('answering twice', 'session_answers_pkey', format(answer, 30, 20));
  PERFORM pg_temp.try('answering a question of another session', 'session_answers_question_id_session_id_fkey',
    format(answer, 31, 20));
  PERFORM pg_temp.try('taking an answer back but keeping its result', 'session_answers_check1',
    'UPDATE session_answers SET answered_at = NULL');

  -- Attempts
  PERFORM pg_temp.try('spectator gets an attempt', 'attempts_session_id_user_id_member_role_fkey',
    'INSERT INTO attempts (id, session_id, user_id) VALUES (pg_temp.id(41), pg_temp.id(20), pg_temp.id(4))');
  PERFORM pg_temp.try('two open attempts', 'attempts_one_open_key',
    'INSERT INTO attempts (id, session_id, user_id, attempt_no) VALUES (pg_temp.id(41), pg_temp.id(20), pg_temp.id(2), 2)');
  PERFORM pg_temp.try('player becomes spectator after starting', 'attempts_session_id_user_id_member_role_fkey',
    $$UPDATE session_members SET role = 'spectator' WHERE user_id = pg_temp.id(2)$$);
  PERFORM pg_temp.try('negative score', 'attempts_score_check', 'UPDATE attempts SET score = -1');
  PERFORM pg_temp.try('ended without a reason', 'attempts_check1',
    $$UPDATE attempts SET status = 'ended', ended_at = now()$$);

  -- Members
  PERFORM pg_temp.try('same nickname in other case', 'session_members_nickname_key', format(member, 20, 'AN'));
  PERFORM pg_temp.try('same nickname in another session', 'ok', format(member, 21, 'An'));

  -- Sessions and PIN
  PERFORM pg_temp.try('PIN of an open session', 'game_sessions_active_pin_key',
    format(session, 22, 'live', 'lobby', '000020', 10, 'now()', 'NULL'));
  PERFORM pg_temp.try('PIN with letters', 'game_sessions_pin_check',
    format(session, 22, 'live', 'lobby', '12a456', 10, 'now()', 'NULL'));
  PERFORM pg_temp.try('live session without a start time', 'game_sessions_check1',
    format(session, 22, 'live', 'lobby', '123456', 10, 'NULL', 'NULL'));
  PERFORM pg_temp.try('async session with spectators', 'game_sessions_check1',
    format(session, 22, 'async', 'open', '123456', 5, 'NULL', 'now()'));
  PERFORM pg_temp.try('cancelled without a reason', 'game_sessions_check2',
    $$UPDATE game_sessions SET status = 'cancelled', ended_at = now() WHERE id = pg_temp.id(21)$$);
  PERFORM pg_temp.try('finish a session', 'ok',
    $$UPDATE game_sessions SET status = 'finished', ended_at = now() WHERE id = pg_temp.id(21)$$);
  PERFORM pg_temp.try('PIN of a finished session', 'ok',
    format(session, 22, 'live', 'lobby', '000021', 10, 'now()', 'NULL'));
  PERFORM pg_temp.try('answer leaked in choices', 'session_questions_choices_check',
    $$INSERT INTO session_questions (id, session_id, position, type, content, time_limit_sec, choices, answer_key)
      VALUES (pg_temp.id(32), pg_temp.id(20), 2, 'single', 'Q', 20, '[{"id": 1, "is_correct": true}]', '{}')$$);

  -- Accounts
  PERFORM pg_temp.try('same username in other case', 'users_username_key',
    $$INSERT INTO users (id, username, email, password_hash) VALUES (pg_temp.id(5), 'USER1', 'a@example.com', 'x')$$);
  PERFORM pg_temp.try('verify an email', 'ok', 'UPDATE users SET email_verified_at = now() WHERE id = pg_temp.id(1)');
  PERFORM pg_temp.try('email verified by someone else', 'users_verified_email_key',
    $$UPDATE users SET email = 'User1@example.com', email_verified_at = now() WHERE id = pg_temp.id(2)$$);
  PERFORM pg_temp.try('clearing an account that is not deleted', 'users_check',
    'UPDATE users SET username = NULL WHERE id = pg_temp.id(3)');

  -- What game-api may not do
  PERFORM pg_temp.try('edit the question copy', 'denied', $$UPDATE session_questions SET answer_key = '[]'$$);
  FOREACH t IN ARRAY ARRAY['users', 'quizzes', 'game_sessions', 'session_questions', 'attempts', 'session_answers'] LOOP
    PERFORM pg_temp.try('delete from ' || t, 'denied', 'DELETE FROM ' || t);
  END LOOP;
  PERFORM pg_temp.try('change a table', 'denied', 'ALTER TABLE users ADD COLUMN x int');
  PERFORM pg_temp.try('create a table', 'denied', 'CREATE TABLE x (id int)');
END $do$;

\pset tuples_only on
\pset format unaligned
SELECT 'constraints ok: ' || count(*) || ' checks' FROM passed;
ROLLBACK;
