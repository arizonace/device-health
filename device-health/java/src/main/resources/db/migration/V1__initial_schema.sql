CREATE TABLE readings (
    reading_id BIGINT GENERATED ALWAYS AS IDENTITY (
        START WITH 1000000
        INCREMENT BY 1
    ) PRIMARY KEY,

    device_name VARCHAR(64) NOT NULL,

    timestamp TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,

    value DOUBLE PRECISION NOT NULL,

    CONSTRAINT uq_readings_device_name_timestamp
        UNIQUE (device_name, timestamp),

    CONSTRAINT ck_readings_device_name_format
        CHECK (device_name ~ '^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$'),

    CONSTRAINT ck_readings_value_is_finite
        CHECK (
            value <> 'NaN'::DOUBLE PRECISION
            AND value <> 'Infinity'::DOUBLE PRECISION
            AND value <> '-Infinity'::DOUBLE PRECISION
        )
);

CREATE INDEX idx_readings_device_name_reading_id_desc
    ON readings (device_name, reading_id DESC);