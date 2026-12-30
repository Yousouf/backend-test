-- One row per ad created manually through POST /ads, used to enforce the publication quota.
-- It is separate from ads so that deleting an ad does not free a slot, and imported ads are not counted.
CREATE TABLE ad_publications (
    id         BIGSERIAL   PRIMARY KEY,
    user_id    UUID        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ad_publications_user_id_created_at_idx ON ad_publications (user_id, created_at);