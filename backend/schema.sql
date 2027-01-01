CREATE TABLE accounts (
    id      uuid PRIMARY KEY, -- uuidv7 must be same id as accounts
    kind    text NOT NULL CHECK (kind IN ('user', 'org')),
    username    text NOT NULL,
    created timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, kind)
);

CREATE UNIQUE INDEX accounts_username_key ON accounts (lower(username));

CREATE TABLE users (
    id    uuid PRIMARY KEY, -- uuidv7 must be same id as accounts
    kind  text NOT NULL DEFAULT 'user' CHECK (kind = 'user'),
    email text NOT NULL,
    display_name text,
    password text NOT NULL, -- will be argon2id hashes 
    FOREIGN KEY (id, kind) REFERENCES accounts (id, kind) ON DELETE CASCADE
);

CREATE UNIQUE INDEX users_email_key ON users (lower(email));

CREATE TABLE orgs (
    id            uuid PRIMARY KEY,
    kind          text NOT NULL DEFAULT 'org' CHECK (kind = 'org'),
    display_name  text,
    email text ,
    FOREIGN KEY (id, kind) REFERENCES accounts (id, kind) ON DELETE CASCADE
);

CREATE TABLE org_members (
    org_id  uuid NOT NULL REFERENCES orgs (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role    text NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'member')),
    joined  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, user_id)
);

CREATE TABLE repos (
    id         uuid PRIMARY KEY, -- uuidv7
    owner_id   uuid NOT NULL REFERENCES accounts (id),
    name       text NOT NULL,
    is_private boolean NOT NULL DEFAULT true,
    created    timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX repos_owner_id_name_key ON repos (owner_id, lower(name));

CREATE INDEX ON org_members (user_id);