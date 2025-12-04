-- LightKid Database Creation Script
-- PostgreSQL

-- Create database (run as superuser)
-- CREATE DATABASE lightkid;

-- Connect to lightkid database before running the rest

-- Enable UUID extension (optional, for future use)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Children table
CREATE TABLE IF NOT EXISTS children (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    nickname VARCHAR(255),
    birth_date DATE NOT NULL,
    gender CHAR(1), -- M, F, or NULL
    theme_color VARCHAR(7), -- hex color
    birth_weight DECIMAL(5,2), -- kg
    birth_height DECIMAL(5,2), -- cm
    notes TEXT
);

CREATE INDEX IF NOT EXISTS idx_children_deleted_at ON children(deleted_at);
CREATE INDEX IF NOT EXISTS idx_children_user_id ON children(user_id);

-- Trackers table
CREATE TABLE IF NOT EXISTS trackers (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    icon VARCHAR(100),
    color VARCHAR(7), -- hex color
    category VARCHAR(50), -- feed, sleep, poop, play, custom
    default_unit VARCHAR(20)
);

CREATE INDEX IF NOT EXISTS idx_trackers_deleted_at ON trackers(deleted_at);
CREATE INDEX IF NOT EXISTS idx_trackers_user_id ON trackers(user_id);

-- Logs table
CREATE TABLE IF NOT EXISTS logs (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    child_id INTEGER NOT NULL REFERENCES children(id) ON DELETE CASCADE,
    tracker_id INTEGER NOT NULL REFERENCES trackers(id) ON DELETE CASCADE,
    logged_at TIMESTAMP WITH TIME ZONE NOT NULL,
    value DECIMAL(10,2),
    unit VARCHAR(20),
    base_value DECIMAL(10,2), -- normalized value (ml, minutes)
    notes TEXT
);

CREATE INDEX IF NOT EXISTS idx_logs_deleted_at ON logs(deleted_at);
CREATE INDEX IF NOT EXISTS idx_logs_child_id ON logs(child_id);
CREATE INDEX IF NOT EXISTS idx_logs_tracker_id ON logs(tracker_id);
CREATE INDEX IF NOT EXISTS idx_logs_logged_at ON logs(logged_at);

-- Milestones table (catalog/master data)
CREATE TABLE IF NOT EXISTS milestones (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    category VARCHAR(100),
    description TEXT,
    age_range VARCHAR(50) -- e.g., "0-3 months", "3-6 months"
);

CREATE INDEX IF NOT EXISTS idx_milestones_deleted_at ON milestones(deleted_at);

-- User Milestones table (child achievements)
CREATE TABLE IF NOT EXISTS user_milestones (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    child_id INTEGER NOT NULL REFERENCES children(id) ON DELETE CASCADE,
    milestone_id INTEGER NOT NULL REFERENCES milestones(id) ON DELETE CASCADE,
    achieved_at DATE,
    notes TEXT,
    UNIQUE(child_id, milestone_id)
);

CREATE INDEX IF NOT EXISTS idx_user_milestones_deleted_at ON user_milestones(deleted_at);
CREATE INDEX IF NOT EXISTS idx_user_milestones_child_id ON user_milestones(child_id);

-- Growth Standards table (reference data)
CREATE TABLE IF NOT EXISTS growth_standards (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE,
    gender CHAR(1) NOT NULL, -- M, F
    age_month INTEGER NOT NULL,
    weight_p3 DECIMAL(5,2),
    weight_p50 DECIMAL(5,2),
    weight_p97 DECIMAL(5,2),
    height_p3 DECIMAL(5,2),
    height_p50 DECIMAL(5,2),
    height_p97 DECIMAL(5,2)
);

CREATE INDEX IF NOT EXISTS idx_growth_standards_deleted_at ON growth_standards(deleted_at);
CREATE INDEX IF NOT EXISTS idx_growth_standards_gender ON growth_standards(gender);
CREATE INDEX IF NOT EXISTS idx_growth_standards_age_month ON growth_standards(age_month);
