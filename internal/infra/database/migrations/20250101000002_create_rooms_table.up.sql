CREATE TABLE IF NOT EXISTS public.rooms
(
    id              serial PRIMARY KEY,
    organization_id int NOT NULL REFERENCES public.organizations(id),
    name            varchar(100) NOT NULL,
    description     text NOT NULL DEFAULT '',
    created_date    timestamptz NOT NULL,
    updated_date    timestamptz NOT NULL,
    deleted_date    timestamptz
);
