-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'customer',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);

-- Create shipments table
CREATE TABLE IF NOT EXISTS shipments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tracking_number VARCHAR(100) UNIQUE NOT NULL,
    courier_id VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    current_location_lat DOUBLE PRECISION,
    current_location_lon DOUBLE PRECISION,
    current_location_address TEXT,
    current_location_city VARCHAR(100),
    current_location_country VARCHAR(100),
    notes TEXT,
    estimated_delivery_hours DOUBLE PRECISION,
    anomaly_flag BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_shipments_tracking_number ON shipments(tracking_number);
CREATE INDEX idx_shipments_courier_id ON shipments(courier_id);
CREATE INDEX idx_shipments_status ON shipments(status);
CREATE INDEX idx_shipments_updated_at ON shipments(updated_at DESC);
CREATE INDEX idx_shipments_anomaly_flag ON shipments(anomaly_flag) WHERE anomaly_flag = TRUE;

-- Create shipment_history table for audit trail
CREATE TABLE IF NOT EXISTS shipment_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    shipment_id UUID NOT NULL,
    tracking_number VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL,
    location_lat DOUBLE PRECISION,
    location_lon DOUBLE PRECISION,
    location_address TEXT,
    location_city VARCHAR(100),
    location_country VARCHAR(100),
    notes TEXT,
    estimated_delivery_hours DOUBLE PRECISION,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (shipment_id) REFERENCES shipments(id) ON DELETE CASCADE
);

CREATE INDEX idx_shipment_history_shipment_id ON shipment_history(shipment_id);
CREATE INDEX idx_shipment_history_tracking_number ON shipment_history(tracking_number);
CREATE INDEX idx_shipment_history_timestamp ON shipment_history(timestamp DESC);

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for updated_at
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_shipments_updated_at BEFORE UPDATE ON shipments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert default admin user (password: admin123)
INSERT INTO users (username, email, password_hash, role)
VALUES ('admin', 'admin@shipment-tracker.com', '$2a$10$8K1p/a0dL3LR9gZ7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z', 'admin')
ON CONFLICT (username) DO NOTHING;

-- Insert test courier user (password: courier123)
INSERT INTO users (username, email, password_hash, role)
VALUES ('courier1', 'courier1@shipment-tracker.com', '$2a$10$8K1p/a0dL3LR9gZ7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z', 'courier')
ON CONFLICT (username) DO NOTHING;

-- Insert test customer user (password: customer123)
INSERT INTO users (username, email, password_hash, role)
VALUES ('customer1', 'customer1@shipment-tracker.com', '$2a$10$8K1p/a0dL3LR9gZ7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z1wO7Q8Z', 'customer')
ON CONFLICT (username) DO NOTHING;
