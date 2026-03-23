-- Portal teams: groups of external consumers who share access to APIs.
-- portal_teams belongs to an organization; portal_team_members links consumers to teams.

CREATE TABLE IF NOT EXISTS portal_teams (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id     UUID        NOT NULL,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_portal_teams_org_id ON portal_teams (org_id);

CREATE TABLE IF NOT EXISTS portal_team_members (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id     UUID        NOT NULL REFERENCES portal_teams(id) ON DELETE CASCADE,
    consumer_id UUID,       -- NULL until the invitee accepts and links their account
    email       TEXT        NOT NULL,
    role        TEXT        NOT NULL DEFAULT 'member',
    status      TEXT        NOT NULL DEFAULT 'invited', -- invited | active | removed
    joined_at   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_portal_team_members_team_id     ON portal_team_members (team_id);
CREATE INDEX IF NOT EXISTS idx_portal_team_members_consumer_id ON portal_team_members (consumer_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_portal_team_members_email ON portal_team_members (team_id, email);
