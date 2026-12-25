-- game-api logs in with a user that is granted this role; migrations run as the owner.
-- Roles are shared by the whole server, so the role may already exist.
DO $$
BEGIN
  CREATE ROLE quiz_app NOLOGIN;
EXCEPTION WHEN duplicate_object THEN NULL;
END $$;
GRANT USAGE ON SCHEMA public TO quiz_app;
GRANT SELECT, INSERT, UPDATE ON
  users, refresh_tokens, password_resets, email_verifications, quizzes, questions, choices,
  game_sessions, session_members, attempts, session_answers TO quiz_app;
-- The question copy never changes once the session exists.
GRANT SELECT, INSERT ON session_questions TO quiz_app;
GRANT DELETE ON refresh_tokens, password_resets, email_verifications, questions, choices, session_members TO quiz_app;
