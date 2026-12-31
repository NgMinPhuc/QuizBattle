-- The role itself stays: other databases on the same server may use it.
REVOKE ALL ON
  users, refresh_tokens, password_resets, email_verifications, quizzes, questions, choices, game_sessions,
  session_questions, session_members, attempts, session_answers FROM quiz_app;
REVOKE USAGE ON SCHEMA public FROM quiz_app;
