CREATE TABLE IF NOT EXISTS public.devices
(
    id                serial PRIMARY KEY,
    organization_id   int NOT NULL REFERENCES public.organizations(id),
    room_id           int REFERENCES public.rooms(id),
    guid              varchar(50) NOT NULL,
    inventory_number  varchar(50) NOT NULL DEFAULT '',
    serial_number     varchar(50) NOT NULL DEFAULT '',
    characteristics   text NOT NULL DEFAULT '',
    category          varchar(20) NOT NULL,
    units             varchar(50),
    power_consumption double precision,
    created_date      timestamptz NOT NULL,
    updated_date      timestamptz NOT NULL,
    deleted_date      timestamptz
);
