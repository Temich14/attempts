-- name: UpsertSubmission :one
INSERT INTO attempt_submissions (attempt_id, answers, raw_score, validation_errors)
VALUES ($1, $2, $3, $4)
ON CONFLICT (attempt_id) DO UPDATE SET
  answers = EXCLUDED.answers,
  raw_score = EXCLUDED.raw_score,
  validation_errors = EXCLUDED.validation_errors,
  created_at = attempt_submissions.created_at
RETURNING *;

-- name: GetSubmissionByAttempt :one
SELECT * FROM attempt_submissions WHERE attempt_id = $1 LIMIT 1;
