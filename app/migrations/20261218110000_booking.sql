-- +goose Up
-- People of a company who take meetings booked on the ending screen.
CREATE TABLE booking_sellers (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    company_id uuid NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    name text NOT NULL,
    email text NOT NULL, -- Google Workspace account
    pipedrive_user_id bigint NOT NULL,
    -- {"1": [["09:00", "12:00"], ["13:00", "18:00"]]}: weekday (0 = Sunday) to
    -- working hours, São Paulo time. A missing day is a day off.
    hours jsonb NOT NULL DEFAULT '{}',
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (company_id, pipedrive_user_id)
);

-- How a form books meetings (models.BookingConfig). Kept out of the form itself because
-- published forms are public and this holds Pipedrive ids.
CREATE TABLE form_booking (
    form_id uuid PRIMARY KEY REFERENCES forms (id) ON DELETE CASCADE,
    config jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE bookings (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    -- One per response: the token that opens the calendar belongs to it.
    response_id uuid NOT NULL UNIQUE REFERENCES responses (id) ON DELETE CASCADE,
    -- Checked at commit, so deleting a company can remove sellers and bookings in any order.
    seller_id uuid NOT NULL REFERENCES booking_sellers (id) DEFERRABLE INITIALLY DEFERRED,
    start_at timestamptz NOT NULL,
    end_at timestamptz NOT NULL,
    meet_url text NOT NULL DEFAULT '',
    pipedrive_activity_id bigint,
    -- pending: the activity still has to be created in Pipedrive (retried in background).
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'success', 'failed')),
    attempts int NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (seller_id, start_at)
);
CREATE INDEX bookings_pending_idx ON bookings (next_attempt_at) WHERE status = 'pending';

-- What the Pipedrive delivery created, so the meeting can be attached to it.
ALTER TABLE integration_deliveries
    ADD COLUMN pipedrive_deal_id bigint,
    ADD COLUMN pipedrive_person_id bigint;

-- +goose Down
ALTER TABLE integration_deliveries DROP COLUMN pipedrive_person_id, DROP COLUMN pipedrive_deal_id;
DROP TABLE bookings;
DROP TABLE form_booking;
DROP TABLE booking_sellers;
