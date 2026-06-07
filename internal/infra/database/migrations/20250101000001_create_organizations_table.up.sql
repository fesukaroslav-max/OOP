CREATE TABLE IF NOT EXISTS public.organizations
(
    id           serial PRIMARY KEY,
    user_id      int NOT NULL REFERENCES public.users(id),
    name         varchar(100) NOT NULL,
    description  text NOT NULL DEFAULT '',
    city         varchar(100) NOT NULL DEFAULT '',
    address      varchar(200) NOT NULL DEFAULT '',
    lat          double precision NOT NULL DEFAULT 0,
    lon          double precision NOT NULL DEFAULT 0,
    created_date timestamptz NOT NULL,
    updated_date timestamptz NOT NULL,
    deleted_date timestamptz
);
