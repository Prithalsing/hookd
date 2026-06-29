CREATE TABLE IF NOT EXISTS webhooks (
    id SERIAL PRIMARY KEY,
    url VARCHAR(255) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS delivery_attempts (
    id SERIAL PRIMARY KEY,
    webhook_id INT REFERENCES webhooks(id),
    event_type VARCHAR(50),
    payload TEXT,
    attempt INT,
    status VARCHAR(20),  -- 'pending', 'delivered', 'failed'
    response_code INT,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS dead_letters (
    id SERIAL PRIMARY KEY,
    webhook_id INT REFERENCES webhooks(id),
    event_type VARCHAR(50),
    payload TEXT,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);