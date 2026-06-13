package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"github.com/travelista/api/internal/config"
)

type Database struct {
	DB *sql.DB
}

func New(cfg *config.DatabaseConfig) (*Database, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("error connecting to database: %w", err)
	}

	log.Println("Database connected successfully")

	// Initialize tables
	if err := initTables(db); err != nil {
		return nil, fmt.Errorf("error initializing tables: %w", err)
	}

	return &Database{DB: db}, nil
}

func initTables(db *sql.DB) error {
	query := `
	-- Enable UUID extension
	CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
	CREATE EXTENSION IF NOT EXISTS "pgcrypto";

	-- Users table
	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		email VARCHAR(255) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL,
		first_name VARCHAR(100) NOT NULL,
		last_name VARCHAR(100) NOT NULL,
		phone VARCHAR(20),
		role VARCHAR(20) DEFAULT 'user',
		is_active BOOLEAN DEFAULT true,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
	CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);

	-- Travel agents table
	CREATE TABLE IF NOT EXISTS travel_agents (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		agency_name VARCHAR(255) NOT NULL,
		license_number VARCHAR(100),
		is_verified BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_travel_agents_user_id ON travel_agents(user_id);

	-- Destinations table
	CREATE TABLE IF NOT EXISTS destinations (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name VARCHAR(255) NOT NULL,
		slug VARCHAR(255) UNIQUE NOT NULL,
		description TEXT,
		country VARCHAR(100) NOT NULL,
		state VARCHAR(100),
		city VARCHAR(100),
		latitude DECIMAL(10,8),
		longitude DECIMAL(11,8),
		timezone VARCHAR(50),
		currency VARCHAR(10),
		language VARCHAR(50),
		best_time_to_visit VARCHAR(255),
		popular_activities TEXT[],
		nearby_attractions TEXT[],
		cover_image_url TEXT,
		gallery_urls TEXT[],
		rating DECIMAL(3,2) DEFAULT 0.00,
		review_count INTEGER DEFAULT 0,
		popularity_score INTEGER DEFAULT 0,
		is_featured BOOLEAN DEFAULT FALSE,
		is_active BOOLEAN DEFAULT TRUE,
		created_by UUID REFERENCES users(id),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		deleted_at TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_destinations_slug ON destinations(slug);
	CREATE INDEX IF NOT EXISTS idx_destinations_country ON destinations(country);
	CREATE INDEX IF NOT EXISTS idx_destinations_is_featured ON destinations(is_featured);

	-- Packages table
	CREATE TABLE IF NOT EXISTS packages (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		agent_id UUID NOT NULL REFERENCES travel_agents(id) ON DELETE CASCADE,
		destination_id UUID NOT NULL REFERENCES destinations(id),
		title VARCHAR(255) NOT NULL,
		slug VARCHAR(255) UNIQUE NOT NULL,
		description TEXT NOT NULL,
		duration_days INTEGER NOT NULL,
		duration_nights INTEGER NOT NULL,
		max_group_size INTEGER,
		min_group_size INTEGER DEFAULT 1,
		difficulty_level VARCHAR(50),
		package_type VARCHAR(50),
		inclusions TEXT[],
		exclusions TEXT[],
		terms_and_conditions TEXT,
		cancellation_policy TEXT,
		base_price DECIMAL(10,2) NOT NULL,
		discount_percentage DECIMAL(5,2) DEFAULT 0.00,
		final_price DECIMAL(10,2) NOT NULL,
		currency VARCHAR(10) DEFAULT 'INR',
		availability_status VARCHAR(50) DEFAULT 'available',
		start_date DATE,
		end_date DATE,
		booking_deadline DATE,
		cover_image_url TEXT,
		rating DECIMAL(3,2) DEFAULT 0.00,
		review_count INTEGER DEFAULT 0,
		booking_count INTEGER DEFAULT 0,
		view_count INTEGER DEFAULT 0,
		is_featured BOOLEAN DEFAULT FALSE,
		is_active BOOLEAN DEFAULT TRUE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		deleted_at TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_packages_agent_id ON packages(agent_id);
	CREATE INDEX IF NOT EXISTS idx_packages_destination_id ON packages(destination_id);
	CREATE INDEX IF NOT EXISTS idx_packages_slug ON packages(slug);

	-- Package itineraries table
	CREATE TABLE IF NOT EXISTS package_itineraries (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		package_id UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
		day_number INTEGER NOT NULL,
		title VARCHAR(255) NOT NULL,
		description TEXT NOT NULL,
		activities TEXT[],
		meals_included TEXT[],
		accommodation_type VARCHAR(100),
		location VARCHAR(255),
		start_time TIME,
		end_time TIME,
		display_order INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(package_id, day_number)
	);

	CREATE INDEX IF NOT EXISTS idx_package_itineraries_package_id ON package_itineraries(package_id);

	-- Bookings table
	CREATE TABLE IF NOT EXISTS bookings (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		booking_number VARCHAR(50) UNIQUE NOT NULL,
		user_id UUID NOT NULL REFERENCES users(id),
		package_id UUID NOT NULL REFERENCES packages(id),
		agent_id UUID NOT NULL REFERENCES travel_agents(id),
		booking_date DATE NOT NULL,
		travel_start_date DATE NOT NULL,
		travel_end_date DATE NOT NULL,
		number_of_travelers INTEGER NOT NULL,
		total_amount DECIMAL(10,2) NOT NULL,
		discount_amount DECIMAL(10,2) DEFAULT 0.00,
		tax_amount DECIMAL(10,2) DEFAULT 0.00,
		final_amount DECIMAL(10,2) NOT NULL,
		currency VARCHAR(10) DEFAULT 'INR',
		payment_status VARCHAR(50) DEFAULT 'pending',
		booking_status VARCHAR(50) DEFAULT 'pending',
		special_requests TEXT,
		cancellation_reason TEXT,
		cancelled_at TIMESTAMP,
		cancelled_by UUID REFERENCES users(id),
		refund_amount DECIMAL(10,2),
		refund_status VARCHAR(50),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_bookings_booking_number ON bookings(booking_number);
	CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings(user_id);
	CREATE INDEX IF NOT EXISTS idx_bookings_package_id ON bookings(package_id);

	-- Booking travelers table
	CREATE TABLE IF NOT EXISTS booking_travelers (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		booking_id UUID NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
		first_name VARCHAR(100) NOT NULL,
		last_name VARCHAR(100) NOT NULL,
		date_of_birth DATE,
		gender VARCHAR(20),
		id_type VARCHAR(50),
		id_number VARCHAR(100),
		nationality VARCHAR(100),
		passport_number VARCHAR(50),
		passport_expiry DATE,
		special_requirements TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_booking_travelers_booking_id ON booking_travelers(booking_id);

	-- Payments table
	CREATE TABLE IF NOT EXISTS payments (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		booking_id UUID NOT NULL REFERENCES bookings(id),
		user_id UUID NOT NULL REFERENCES users(id),
		payment_method VARCHAR(50) NOT NULL,
		payment_gateway VARCHAR(50) NOT NULL,
		transaction_id VARCHAR(255) UNIQUE,
		gateway_transaction_id VARCHAR(255),
		amount DECIMAL(10,2) NOT NULL,
		currency VARCHAR(10) DEFAULT 'INR',
		status VARCHAR(50) DEFAULT 'pending',
		payment_type VARCHAR(50) DEFAULT 'full',
		failure_reason TEXT,
		paid_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_payments_booking_id ON payments(booking_id);
	CREATE INDEX IF NOT EXISTS idx_payments_user_id ON payments(user_id);
	CREATE INDEX IF NOT EXISTS idx_payments_transaction_id ON payments(transaction_id);

	-- Refunds table
	CREATE TABLE IF NOT EXISTS refunds (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		payment_id UUID NOT NULL REFERENCES payments(id),
		booking_id UUID NOT NULL REFERENCES bookings(id),
		user_id UUID NOT NULL REFERENCES users(id),
		refund_amount DECIMAL(10,2) NOT NULL,
		refund_reason TEXT,
		refund_method VARCHAR(50),
		gateway_refund_id VARCHAR(255),
		status VARCHAR(50) DEFAULT 'pending',
		processed_at TIMESTAMP,
		processed_by UUID REFERENCES users(id),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_refunds_payment_id ON refunds(payment_id);
	CREATE INDEX IF NOT EXISTS idx_refunds_booking_id ON refunds(booking_id);
	`

	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("error creating tables: %w", err)
	}

	log.Println("Database tables initialized successfully")
	return nil
}

func (d *Database) Close() error {
	return d.DB.Close()
}

// Made with Bob
