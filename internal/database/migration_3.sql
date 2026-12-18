ALTER TABLE operators ADD COLUMN username TEXT NOT NULL DEFAULT '';
ALTER TABLE operators ADD COLUMN role TEXT NOT NULL DEFAULT 'registrador' CHECK (role IN ('administrador', 'registrador'));
ALTER TABLE operators ADD COLUMN credential_salt BLOB NOT NULL DEFAULT X'';
ALTER TABLE operators ADD COLUMN credential_hash BLOB NOT NULL DEFAULT X'';
CREATE UNIQUE INDEX idx_operators_username ON operators(username COLLATE NOCASE) WHERE username <> '';
