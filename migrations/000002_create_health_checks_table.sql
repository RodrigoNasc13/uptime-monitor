-- +goose Up

CREATE TABLE health_checks (
    id SERIAL PRIMARY KEY,
    service_id INT REFERENCES services(id),
    status_code INT,
    response_time_ms INT,
    success BOOLEAN,
    checked_at TIMESTAMP DEFAULT NOW()
);

-- +goose Down
DROP TABLE health_checks;