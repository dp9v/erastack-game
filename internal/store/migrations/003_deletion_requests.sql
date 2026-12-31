-- When the user asked for the account to be deleted; null otherwise.
ALTER TABLE users ADD COLUMN delete_requested_at INTEGER;
