CREATE TABLE IF NOT EXISTS public.events
(
    id           serial PRIMARY KEY,
    device_id    int NOT NULL REFERENCES public.devices(id),
    room_id      int NOT NULL REFERENCES public.rooms(id),
    action       varchar(50) NOT NULL,
    created_date timestamptz NOT NULL,
    updated_date timestamptz NOT NULL,
    deleted_date timestamptz
);
