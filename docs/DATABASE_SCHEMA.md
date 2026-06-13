
# Travelista - Database Schema Documentation

## Overview

This document outlines the complete PostgreSQL database schema for the Travelista platform, including all tables, relationships, indexes, and constraints.

## Database Design Principles

- **Normalization**: 3NF (Third Normal Form) for data integrity
- **Soft Deletes**: Use `deleted_at` timestamp for soft deletion
- **Audit Trail**: Track `created_at`, `updated_at` for all tables
- **UUID Primary Keys**: Use UUIDs for distributed system compatibility
- **Indexes**: Strategic indexing for query performance
- **Foreign Keys**: Enforce referential integrity
- **JSONB**: Use for flexible schema fields (metadata, settings)

## Entity Relationship Diagram

```mermaid
erDiagram
    users ||--o{ bookings : creates
    users ||--o{ reviews : writes
    users ||--o{ experiences : shares
    users ||--o{ wishlists : has
    users ||--o{ notifications : receives
    users ||--o{ chat_messages : sends
    users ||--o{ user_followers : follows
    users ||--o{ wallets : owns
    
    travel_agents ||--|| users : extends
    travel_agents ||--o{ packages : creates
    travel_agents ||--o{ agent_earnings : earns
    
    drivers ||--|| users : extends
    drivers ||--o{ trips : assigned
    drivers ||--o{ driver_earnings : earns
    drivers ||--o{ driver_expenses : logs
    
    destinations ||--o{ packages : contains
    destinations ||--o{ destination_media : has
    
    packages ||--o{ package_itineraries : includes
    packages ||--o{ bookings : booked
    packages ||--o{ reviews : reviewed
    packages ||--o{ package_media : has
    
    vehicles ||--o{ trips : used
    vehicles ||--o{ vehicle_maintenance : requires
    
    bookings ||--o{ payments : paid
    bookings ||--o{ trips : generates
    bookings ||--o{ booking_travelers : includes
    
    experiences ||--o{ experience_media : contains
    experiences ||--o{ experience_likes : receives
    experiences ||--o{ experience_comments : has
    
    payments ||--o{ refunds : may_have
```

## Core Tables

### 1. users
Primary user table for all user types.

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    phone VARCHAR(20),
    phone_verified BOOLEAN DEFAULT FALSE,
    email_verified BOOLEAN DEFAULT FALSE,
    avatar_url TEXT,
    date_of_birth DATE,
    gender VARCHAR(20),
    bio TEXT,
    address JSONB,
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    status VARCHAR(50) DEFAULT 'active',
    preferences JSONB DEFAULT '{}',
    two_factor_enabled BOOLEAN DEFAULT FALSE,
    two_factor_secret VARCHAR(255),
    last_login_at TIMESTAMP,
    last_login_ip VARCHAR(45),
    email_verification_token VARCHAR(255),
    email_verification_expires_at TIMESTAMP,
    password_reset_token VARCHAR(255),
    password_reset_expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    
    CONSTRAINT check_role CHECK (role IN ('admin', 'travel_agent', 'user', 'driver')),
    CONSTRAINT check_status CHECK (status IN ('active', 'inactive', 'suspended', 'banned'))
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_status ON users(status);
CREATE INDEX idx_users_deleted_at ON users(deleted_at);
```

### 2. oauth_accounts
OAuth provider accounts linked to users.

```sql
CREATE TABLE oauth_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider VARCHAR(50) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,
    access_token TEXT,
    refresh_token TEXT,
    token_expires_at TIMESTAMP,
    profile_data JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(provider, provider_user_id),
    CONSTRAINT check_provider CHECK (provider IN ('google', 'apple', 'facebook'))
);

CREATE INDEX idx_oauth_user_id ON oauth_accounts(user_id);
CREATE INDEX idx_oauth_provider ON oauth_accounts(provider);
```

### 3. sessions
User session management.

```sql
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token VARCHAR(500) UNIQUE NOT NULL,
    refresh_token VARCHAR(500) UNIQUE,
    device_info JSONB,
    ip_address VARCHAR(45),
    user_agent TEXT,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_activity_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_token ON sessions(token);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
```

### 4. travel_agents
Extended profile for travel agents.

```sql
CREATE TABLE travel_agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    company_name VARCHAR(255) NOT NULL,
    company_registration_number VARCHAR(100),
    license_number VARCHAR(100),
    license_expiry_date DATE,
    business_address JSONB,
    commission_rate DECIMAL(5,2) DEFAULT 10.00,
    verification_status VARCHAR(50) DEFAULT 'pending',
    verification_documents JSONB,
    verified_at TIMESTAMP,
    verified_by UUID REFERENCES users(id),
    rating DECIMAL(3,2) DEFAULT 0.00,
    total_bookings INTEGER DEFAULT 0,
    total_revenue DECIMAL(12,2) DEFAULT 0.00,
    bank_details JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_verification_status CHECK (verification_status IN ('pending', 'approved', 'rejected', 'suspended'))
);

CREATE INDEX idx_travel_agents_user_id ON travel_agents(user_id);
CREATE INDEX idx_travel_agents_verification_status ON travel_agents(verification_status);
CREATE INDEX idx_travel_agents_rating ON travel_agents(rating);
```

### 5. drivers
Extended profile for drivers.

```sql
CREATE TABLE drivers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    license_number VARCHAR(100) NOT NULL,
    license_expiry_date DATE NOT NULL,
    license_type VARCHAR(50),
    vehicle_id UUID REFERENCES vehicles(id),
    verification_status VARCHAR(50) DEFAULT 'pending',
    verification_documents JSONB,
    verified_at TIMESTAMP,
    verified_by UUID REFERENCES users(id),
    rating DECIMAL(3,2) DEFAULT 0.00,
    total_trips INTEGER DEFAULT 0,
    total_earnings DECIMAL(12,2) DEFAULT 0.00,
    availability_status VARCHAR(50) DEFAULT 'available',
    current_location JSONB,
    bank_details JSONB,
    emergency_contact JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_verification_status CHECK (verification_status IN ('pending', 'approved', 'rejected', 'suspended')),
    CONSTRAINT check_availability_status CHECK (availability_status IN ('available', 'on_trip', 'offline', 'unavailable'))
);

CREATE INDEX idx_drivers_user_id ON drivers(user_id);
CREATE INDEX idx_drivers_vehicle_id ON drivers(vehicle_id);
CREATE INDEX idx_drivers_verification_status ON drivers(verification_status);
CREATE INDEX idx_drivers_availability_status ON drivers(availability_status);
```

## Destination & Package Tables

### 6. destinations
Travel destinations.

```sql
CREATE TABLE destinations (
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
    average_temperature JSONB,
    popular_activities TEXT[],
    nearby_attractions TEXT[],
    cover_image_url TEXT,
    gallery_urls TEXT[],
    rating DECIMAL(3,2) DEFAULT 0.00,
    review_count INTEGER DEFAULT 0,
    popularity_score INTEGER DEFAULT 0,
    is_featured BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    metadata JSONB DEFAULT '{}',
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX idx_destinations_slug ON destinations(slug);
CREATE INDEX idx_destinations_country ON destinations(country);
CREATE INDEX idx_destinations_city ON destinations(city);
CREATE INDEX idx_destinations_is_featured ON destinations(is_featured);
CREATE INDEX idx_destinations_rating ON destinations(rating);
CREATE INDEX idx_destinations_popularity_score ON destinations(popularity_score);
CREATE INDEX idx_destinations_location ON destinations USING GIST (ll_to_earth(latitude, longitude));
```

### 7. destination_media
Media files for destinations.

```sql
CREATE TABLE destination_media (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id UUID NOT NULL REFERENCES destinations(id) ON DELETE CASCADE,
    media_type VARCHAR(50) NOT NULL,
    url TEXT NOT NULL,
    thumbnail_url TEXT,
    title VARCHAR(255),
    description TEXT,
    display_order INTEGER DEFAULT 0,
    uploaded_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_media_type CHECK (media_type IN ('image', 'video', '360_image', 'vr_content'))
);

CREATE INDEX idx_destination_media_destination_id ON destination_media(destination_id);
CREATE INDEX idx_destination_media_type ON destination_media(media_type);
```

### 8. packages
Tour packages created by travel agents.

```sql
CREATE TABLE packages (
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
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    
    CONSTRAINT check_difficulty_level CHECK (difficulty_level IN ('easy', 'moderate', 'challenging', 'difficult')),
    CONSTRAINT check_package_type CHECK (package_type IN ('adventure', 'leisure', 'cultural', 'wildlife', 'beach', 'mountain', 'religious', 'honeymoon', 'family', 'group')),
    CONSTRAINT check_availability_status CHECK (availability_status IN ('available', 'sold_out', 'upcoming', 'expired'))
);

CREATE INDEX idx_packages_agent_id ON packages(agent_id);
CREATE INDEX idx_packages_destination_id ON packages(destination_id);
CREATE INDEX idx_packages_slug ON packages(slug);
CREATE INDEX idx_packages_is_featured ON packages(is_featured);
CREATE INDEX idx_packages_rating ON packages(rating);
CREATE INDEX idx_packages_final_price ON packages(final_price);
CREATE INDEX idx_packages_availability_status ON packages(availability_status);
```

### 9. package_itineraries
Day-by-day itinerary for packages.

```sql
CREATE TABLE package_itineraries (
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

CREATE INDEX idx_package_itineraries_package_id ON package_itineraries(package_id);
CREATE INDEX idx_package_itineraries_day_number ON package_itineraries(day_number);
```

### 10. package_media
Media files for packages.

```sql
CREATE TABLE package_media (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    media_type VARCHAR(50) NOT NULL,
    url TEXT NOT NULL,
    thumbnail_url TEXT,
    title VARCHAR(255),
    description TEXT,
    display_order INTEGER DEFAULT 0,
    uploaded_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_media_type CHECK (media_type IN ('image', 'video', 'document'))
);

CREATE INDEX idx_package_media_package_id ON package_media(package_id);
CREATE INDEX idx_package_media_type ON package_media(media_type);
```

## Booking & Payment Tables

### 11. bookings
Customer bookings.

```sql
CREATE TABLE bookings (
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
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_payment_status CHECK (payment_status IN ('pending', 'processing', 'completed', 'failed', 'refunded', 'partially_refunded')),
    CONSTRAINT check_booking_status CHECK (booking_status IN ('pending', 'confirmed', 'in_progress', 'completed', 'cancelled', 'no_show')),
    CONSTRAINT check_refund_status CHECK (refund_status IN ('pending', 'processing', 'completed', 'rejected'))
);

CREATE INDEX idx_bookings_booking_number ON bookings(booking_number);
CREATE INDEX idx_bookings_user_id ON bookings(user_id);
CREATE INDEX idx_bookings_package_id ON bookings(package_id);
CREATE INDEX idx_bookings_agent_id ON bookings(agent_id);
CREATE INDEX idx_bookings_payment_status ON bookings(payment_status);
CREATE INDEX idx_bookings_booking_status ON bookings(booking_status);
CREATE INDEX idx_bookings_travel_start_date ON bookings(travel_start_date);
```

### 12. booking_travelers
Individual travelers in a booking.

```sql
CREATE TABLE booking_travelers (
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
    emergency_contact JSONB,
    special_requirements TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_booking_travelers_booking_id ON booking_travelers(booking_id);
```

### 13. payments
Payment transactions.

```sql
CREATE TABLE payments (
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
    gateway_response JSONB,
    failure_reason TEXT,
    paid_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_payment_method CHECK (payment_method IN ('credit_card', 'debit_card', 'upi', 'net_banking', 'wallet', 'emi')),
    CONSTRAINT check_payment_gateway CHECK (payment_gateway IN ('razorpay', 'stripe', 'paypal')),
    CONSTRAINT check_status CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'cancelled', 'refunded')),
    CONSTRAINT check_payment_type CHECK (payment_type IN ('full', 'partial', 'advance', 'installment'))
);

CREATE INDEX idx_payments_booking_id ON payments(booking_id);
CREATE INDEX idx_payments_user_id ON payments(user_id);
CREATE INDEX idx_payments_transaction_id ON payments(transaction_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_created_at ON payments(created_at);
```

### 14. refunds
Refund transactions.

```sql
CREATE TABLE refunds (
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
    gateway_response JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_status CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'cancelled'))
);

CREATE INDEX idx_refunds_payment_id ON refunds(payment_id);
CREATE INDEX idx_refunds_booking_id ON refunds(booking_id);
CREATE INDEX idx_refunds_user_id ON refunds(user_id);
CREATE INDEX idx_refunds_status ON refunds(status);
```

## Vehicle & Trip Tables

### 15. vehicles
Vehicle inventory.

```sql
CREATE TABLE vehicles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_number VARCHAR(50) UNIQUE NOT NULL,
    vehicle_type VARCHAR(50) NOT NULL,
    make VARCHAR(100) NOT NULL,
    model VARCHAR(100) NOT NULL,
    year INTEGER NOT NULL,
    color VARCHAR(50),
    seat_capacity INTEGER NOT NULL,
    fuel_type VARCHAR(50),
    transmission_type VARCHAR(50),
    features TEXT[],
    registration_number VARCHAR(100) UNIQUE NOT NULL,
    registration_expiry DATE,
    insurance_number VARCHAR(100),
    insurance_expiry DATE,
    insurance_provider VARCHAR(255),
    pollution_certificate_number VARCHAR(100),
    pollution_certificate_expiry DATE,
    fitness_certificate_number VARCHAR(100),
    fitness_certificate_expiry DATE,
    ownership_type VARCHAR(50),
    purchase_date DATE,
    purchase_price DECIMAL(10,2),
    current_mileage INTEGER,
    status VARCHAR(50) DEFAULT 'available',
    condition VARCHAR(50) DEFAULT 'good',
    images TEXT[],
    documents JSONB,
    metadata JSONB DEFAULT '{}',
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    
    CONSTRAINT check_vehicle_type CHECK (vehicle_type IN ('sedan', 'suv', 'van', 'bus', 'luxury', 'bike', 'tempo_traveller')),
    CONSTRAINT check_fuel_type CHECK (fuel_type IN ('petrol', 'diesel', 'electric', 'hybrid', 'cng')),
    CONSTRAINT check_transmission_type CHECK (transmission_type IN ('manual', 'automatic')),
    CONSTRAINT check_status CHECK (status IN ('available', 'in_use', 'maintenance', 'retired')),
    CONSTRAINT check_condition CHECK (condition IN ('excellent', 'good', 'fair', 'poor'))
);

CREATE INDEX idx_vehicles_vehicle_number ON vehicles(vehicle_number);
CREATE INDEX idx_vehicles_vehicle_type ON vehicles(vehicle_type);
CREATE INDEX idx_vehicles_status ON vehicles(status);
CREATE INDEX idx_vehicles_registration_number ON vehicles(registration_number);
```

### 16. vehicle_maintenance
Vehicle maintenance logs.

```sql
CREATE TABLE vehicle_maintenance (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    maintenance_type VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    cost DECIMAL(10,2),
    mileage_at_maintenance INTEGER,
    service_provider VARCHAR(255),
    scheduled_date DATE,
    completed_date DATE,
    next_service_date DATE,
    status VARCHAR(50) DEFAULT 'scheduled',
    parts_replaced TEXT[],
    documents JSONB,
    notes TEXT,
    performed_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_maintenance_type CHECK (maintenance_type IN ('routine', 'repair', 'inspection', 'emergency', 'upgrade')),
    CONSTRAINT check_status CHECK (status IN ('scheduled', 'in_progress', 'completed', 'cancelled'))
);

CREATE INDEX idx_vehicle_maintenance_vehicle_id ON vehicle_maintenance(vehicle_id);
CREATE INDEX idx_vehicle_maintenance_status ON vehicle_maintenance(status);
CREATE INDEX idx_vehicle_maintenance_scheduled_date ON vehicle_maintenance(scheduled_date);
```

### 17. trips
Actual trips with driver and vehicle assignment.

```sql
CREATE TABLE trips (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_number VARCHAR(50) UNIQUE NOT NULL,
    booking_id UUID NOT NULL REFERENCES bookings(id),
    driver_id UUID REFERENCES drivers(id),
    vehicle_id UUID REFERENCES vehicles(id),
    start_location JSONB NOT NULL,
    end_location JSONB NOT NULL,
    waypoints JSONB,
    planned_start_time TIMESTAMP NOT NULL,
    planned_end_time TIMESTAMP NOT NULL,
    actual_start_time TIMESTAMP,
    actual_end_time TIMESTAMP,
    start_mileage INTEGER,
    end_mileage INTEGER,
    total_distance DECIMAL(10,2),
    status VARCHAR(50) DEFAULT 'scheduled',
    route_data JSONB,
    tracking_enabled BOOLEAN DEFAULT TRUE,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_status CHECK (status IN ('scheduled', 'in_progress', 'completed', 'cancelled', 'delayed'))
);

CREATE INDEX idx_trips_trip_number ON trips(trip_number);
CREATE INDEX idx_trips_booking_id ON trips(booking_id);
CREATE INDEX idx_trips_driver_id ON trips(driver_id);
CREATE INDEX idx_trips_vehicle_id ON trips(vehicle_id);
CREATE INDEX idx_trips_status ON trips(status);
CREATE INDEX idx_trips_planned_start_time ON trips(planned_start_time);
```

### 18. trip_tracking
Real-time GPS tracking data.

```sql
CREATE TABLE trip_tracking (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    trip_id UUID NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    latitude DECIMAL(10,8) NOT NULL,
    longitude DECIMAL(11,8) NOT NULL,
    speed DECIMAL(5,2),
    heading DECIMAL(5,2),
    accuracy DECIMAL(5,2),
    altitude DECIMAL(8,2),
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_trip_tracking_trip_id ON trip_tracking(trip_id);
CREATE INDEX idx_trip_tracking_timestamp ON trip_tracking(timestamp);
CREATE INDEX idx_trip_tracking_location ON trip_tracking USING GIST (ll_to_earth(latitude, longitude));
```

## Review & Rating Tables

### 19. reviews
Reviews for packages and agents.

```sql
CREATE TABLE reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    booking_id UUID NOT NULL REFERENCES bookings(id),
    package_id UUID NOT NULL REFERENCES packages(id),
    agent_id UUID NOT NULL REFERENCES travel_agents(id),
    driver_id UUID REFERENCES drivers(id),
    overall_rating DECIMAL(2,1) NOT NULL,
    package_rating DECIMAL(2,1),
    agent_rating DECIMAL(2,1),
    driver_rating DECIMAL(2,1),
    vehicle_rating DECIMAL(2,1),
    title VARCHAR(255),
    comment TEXT,
    pros TEXT,
    cons TEXT,
    images TEXT[],
    is_verified BOOLEAN DEFAULT FALSE,
    is_featured BOOLEAN DEFAULT FALSE,
    helpful_count INTEGER DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending',
    moderated_by UUID REFERENCES users(id),
    moderated_at TIMESTAMP,
    agent_response TEXT,
    agent_responded_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    
    CONSTRAINT check_overall_rating CHECK (overall_rating >= 1 AND overall_rating <= 5),
    CONSTRAINT check_status CHECK (status IN ('pending', 'approved', 'rejected', 'flagged')),
    UNIQUE(user_id, booking_id)
);

CREATE INDEX idx_reviews_user_id ON reviews(user_id);
CREATE INDEX idx_reviews_booking_id ON reviews(booking_id);
CREATE INDEX idx_reviews_package_id ON reviews(package_id);
CREATE INDEX idx_reviews_agent_id ON reviews(agent_id);
CREATE INDEX idx_reviews_driver_id ON reviews(driver_id);
CREATE INDEX idx_reviews_overall_rating ON reviews(overall_rating);
CREATE INDEX idx_reviews_status ON reviews(status);
CREATE INDEX idx_reviews_is_featured ON reviews(is_featured);
```

### 20. review_helpful
Track helpful votes on reviews.

```sql
CREATE TABLE review_helpful (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    review_id UUID NOT NULL REFERENCES reviews(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    is_helpful BOOLEAN NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(review_id, user_id)
);

CREATE INDEX idx_review_helpful_review_id ON review_helpful(review_id);
CREATE INDEX idx_review_helpful_user_id ON review_helpful(user_id);
```

## Social & Experience Tables

### 21. experiences
User-shared travel experiences.

```sql
CREATE TABLE experiences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    booking_id UUID REFERENCES bookings(id),
    destination_id UUID REFERENCES destinations(id),
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    experience_type VARCHAR(50) NOT NULL,
    tags TEXT[],
    location VARCHAR(255),
    travel_date DATE,
    visibility VARCHAR(50) DEFAULT 'public',
    like_count INTEGER DEFAULT 0,
    comment_count INTEGER DEFAULT 0,
    share_count INTEGER DEFAULT 0,
    view_count INTEGER DEFAULT 0,
    is_featured BOOLEAN DEFAULT FALSE,
    status VARCHAR(50) DEFAULT 'published',
    moderated_by UUID REFERENCES users(id),
    moderated_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    
    CONSTRAINT check_experience_type CHECK (experience_type IN ('story', 'blog', 'reel', 'photo', 'tip', 'journal')),
    CONSTRAINT check_visibility CHECK (visibility IN ('public', 'private', 'followers_only')),
    CONSTRAINT check_status CHECK (status IN ('draft', 'published', 'archived', 'flagged', 'removed'))
);

CREATE INDEX idx_experiences_user_id ON experiences(user_id);
CREATE INDEX idx_experiences_destination_id ON experiences(destination_id);
CREATE INDEX idx_experiences_experience_type ON experiences(experience_type);
CREATE INDEX idx_experiences_visibility ON experiences(visibility);
CREATE INDEX idx_experiences_status ON experiences(status);
CREATE INDEX idx_experiences_is_featured ON experiences(is_featured);
CREATE INDEX idx_experiences_created_at ON experiences(created_at);
```

### 22. experience_media
Media files for experiences.

```sql
CREATE TABLE experience_media (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experience_id UUID NOT NULL REFERENCES experiences(id) ON DELETE CASCADE,
    media_type VARCHAR(50) NOT NULL,
    url TEXT NOT NULL,
    thumbnail_url TEXT,
    caption TEXT,
    display_order INTEGER DEFAULT 0,
    duration INTEGER,
    width INTEGER,
    height INTEGER,
    size_bytes BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_media_type CHECK (media_type IN ('image', 'video', 'audio'))
);

CREATE INDEX idx_experience_media_experience_id ON experience_media(experience_id);
CREATE INDEX idx_experience_media_type ON experience_media(media_type);
```

### 23. experience_likes
Likes on experiences.

```sql
CREATE TABLE experience_likes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experience_id UUID NOT NULL REFERENCES experiences(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(experience_id, user_id)
);

CREATE INDEX idx_experience_likes_experience_id ON experience_likes(experience_id);
CREATE INDEX idx_experience_likes_user_id ON experience_likes(user_id);
```

### 24. experience_comments
Comments on experiences.

```sql
CREATE TABLE experience_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experience_id UUID NOT NULL REFERENCES experiences(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    parent_comment_id UUID REFERENCES experience_comments(id),
    content TEXT NOT NULL,
    like_count INTEGER DEFAULT 0,
    status VARCHAR(50) DEFAULT 'published',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    
    CONSTRAINT check_status CHECK (status IN ('published', 'flagged', 'removed'))
);

CREATE INDEX idx_experience_comments_experience_id ON experience_comments(experience_id);
CREATE INDEX idx_experience_comments_user_id ON experience_comments(user_id);
CREATE INDEX idx_experience_comments_parent_comment_id ON experience_comments(parent_comment_id);
CREATE INDEX idx_experience_comments_created_at ON experience_comments(created_at);
```

### 25. user_followers
User follow relationships.

```sql
CREATE TABLE user_followers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    follower_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    following_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(follower_id, following_id),
    CONSTRAINT check_not_self_follow CHECK (follower_id != following_id)
);

CREATE INDEX idx_user_followers_follower_id ON user_followers(follower_id);
CREATE INDEX idx_user_followers_following_id ON user_followers(following_id);
```

## Wishlist & Favorites

### 26. wishlists
User wishlists for packages.

```sql
CREATE TABLE wishlists (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    package_id UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(user_id, package_id)
);

CREATE INDEX idx_wishlists_user_id ON wishlists(user_id);
CREATE INDEX idx_wishlists_package_id ON wishlists(package_id);
```

## Communication Tables

### 27. chat_rooms
Chat rooms for conversations.

```sql
CREATE TABLE chat_rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_type VARCHAR(50) NOT NULL,
    booking_id UUID REFERENCES bookings(id),
    name VARCHAR(255),
    participants UUID[] NOT NULL,
    last_message_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_room_type CHECK (room_type IN ('booking', 'support', 'group', 'direct'))
);

CREATE INDEX idx_chat_rooms_room_type ON chat_rooms(room_type);
CREATE INDEX idx_chat_rooms_booking_id ON chat_rooms(booking_id);
CREATE INDEX idx_chat_rooms_participants ON chat_rooms USING GIN(participants);
```

### 28. chat_messages
Chat messages.

```sql
CREATE TABLE chat_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID NOT NULL REFERENCES chat_rooms(id) ON DELETE CASCADE,
    sender_id UUID NOT NULL REFERENCES users(id),
    message_type VARCHAR(50) DEFAULT 'text',
    content TEXT,
    media_url TEXT,
    metadata JSONB,
    is_read BOOLEAN DEFAULT FALSE,
    read_by UUID[],
    read_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    
    CONSTRAINT check_message_type CHECK (message_type IN ('text', 'image', 'video', 'audio', 'file', 'location', 'system'))
);

CREATE INDEX idx_chat_messages_room_id ON chat_messages(room_id);
CREATE INDEX idx_chat_messages_sender_id ON chat_messages(sender_id);
CREATE INDEX idx_chat_messages_created_at ON chat_messages(created_at);
```

### 29. notifications
User notifications.

```sql
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notification_type VARCHAR(50) NOT NULL,
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    data JSONB,
    action_url TEXT,
    is_read BOOLEAN DEFAULT FALSE,
    read_at TIMESTAMP,
    priority VARCHAR(50) DEFAULT 'normal',
    channel VARCHAR(50) DEFAULT 'in_app',
    sent_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_notification_type CHECK (notification_type IN ('booking', 'payment', 'trip', 'review', 'social', 'promotion', 'system', 'alert')),
    CONSTRAINT check_priority CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
    CONSTRAINT check_channel CHECK (channel IN ('in_app', 'email', 'sms', 'push'))
);

CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_is_read ON notifications(is_read);
CREATE INDEX idx_notifications_notification_type ON notifications(notification_type);
CREATE INDEX idx_notifications_created_at ON notifications(created_at);
```

## Financial Tables

### 30. wallets
User wallet for storing balance.

```sql
CREATE TABLE wallets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance DECIMAL(10,2) DEFAULT 0.00,
    currency VARCHAR(10) DEFAULT 'INR',
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_status CHECK (status IN ('active', 'frozen', 'closed'))
);

CREATE INDEX idx_wallets_user_id ON wallets(user_id);
```

### 31. wallet_transactions
Wallet transaction history.

```sql
CREATE TABLE wallet_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wallet_id UUID NOT NULL REFERENCES wallets(id) ON DELETE CASCADE,
    transaction_type VARCHAR(50) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    balance_before DECIMAL(10,2) NOT NULL,
    balance_after DECIMAL(10,2) NOT NULL,
    reference_type VARCHAR(50),
    reference_id UUID,
    description TEXT,
    status VARCHAR(50) DEFAULT 'completed',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_transaction_type CHECK (transaction_type IN ('credit', 'debit', 'refund', 'cashback', 'bonus')),
    CONSTRAINT check_status CHECK (status IN ('pending', 'completed', 'failed', 'reversed'))
);

CREATE INDEX idx_wallet_transactions_wallet_id ON wallet_transactions(wallet_id);
CREATE INDEX idx_wallet_transactions_transaction_type ON wallet_transactions(transaction_type);
CREATE INDEX idx_wallet_transactions_created_at ON wallet_transactions(created_at);
```

### 32. agent_earnings
Travel agent earnings tracking.

```sql
CREATE TABLE agent_earnings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id UUID NOT NULL REFERENCES travel_agents(id) ON DELETE CASCADE,
    booking_id UUID NOT NULL REFERENCES bookings(id),
    booking_amount DECIMAL(10,2) NOT NULL,
    commission_rate DECIMAL(5,2) NOT NULL,
    commission_amount DECIMAL(10,2) NOT NULL,
    tax_amount DECIMAL(10,2) DEFAULT 0.00,
    net_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    payout_date DATE,
    payout_reference VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_status CHECK (status IN ('pending', 'approved', 'paid', 'on_hold', 'cancelled'))
);

CREATE INDEX idx_agent_earnings_agent_id ON agent_earnings(agent_id);
CREATE INDEX idx_agent_earnings_booking_id ON agent_earnings(booking_id);
CREATE INDEX idx_agent_earnings_status ON agent_earnings(status);
CREATE INDEX idx_agent_earnings_payout_date ON agent_earnings(payout_date);
```

### 33. driver_earnings
Driver earnings tracking.

```sql
CREATE TABLE driver_earnings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    trip_id UUID NOT NULL REFERENCES trips(id),
    base_amount DECIMAL(10,2) NOT NULL,
    bonus_amount DECIMAL(10,2) DEFAULT 0.00,
    deduction_amount DECIMAL(10,2) DEFAULT 0.00,
    net_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    payout_date DATE,
    payout_reference VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_status CHECK (status IN ('pending', 'approved', 'paid', 'on_hold', 'cancelled'))
);

CREATE INDEX idx_driver_earnings_driver_id ON driver_earnings(driver_id);
CREATE INDEX idx_driver_earnings_trip_id ON driver_earnings(trip_id);
CREATE INDEX idx_driver_earnings_status ON driver_earnings(status);
CREATE INDEX idx_driver_earnings_payout_date ON driver_earnings(payout_date);
```

### 34. driver_expenses
Driver expense logging.

```sql
CREATE TABLE driver_expenses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    driver_id UUID NOT NULL REFERENCES drivers(id) ON DELETE CASCADE,
    trip_id UUID REFERENCES trips(id),
    expense_type VARCHAR(50) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    description TEXT,
    receipt_url TEXT,
    expense_date DATE NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_expense_type CHECK (expense_type IN ('fuel', 'toll', 'parking', 'maintenance', 'food', 'accommodation', 'other')),
    CONSTRAINT check_status CHECK (status IN ('pending', 'approved', 'rejected', 'reimbursed'))
);

CREATE INDEX idx_driver_expenses_driver_id ON driver_expenses(driver_id);
CREATE INDEX idx_driver_expenses_trip_id ON driver_expenses(trip_id);
CREATE INDEX idx_driver_expenses_expense_type ON driver_expenses(expense_type);
CREATE INDEX idx_driver_expenses_status ON driver_expenses(status);
CREATE INDEX idx_driver_expenses_expense_date ON driver_expenses(expense_date);
```

## Promotional & Marketing Tables

### 35. coupons
Promotional coupons.

```sql
CREATE TABLE coupons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    discount_type VARCHAR(50) NOT NULL,
    discount_value DECIMAL(10,2) NOT NULL,
    max_discount_amount DECIMAL(10,2),
    min_booking_amount DECIMAL(10,2),
    usage_limit INTEGER,
    usage_count INTEGER DEFAULT 0,
    user_usage_limit INTEGER DEFAULT 1,
    applicable_to VARCHAR(50) DEFAULT 'all',
    applicable_ids UUID[],
    valid_from TIMESTAMP NOT NULL,
    valid_until TIMESTAMP NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    terms_and_conditions TEXT,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_discount_type CHECK (discount_type IN ('percentage', 'fixed', 'cashback')),
    CONSTRAINT check_applicable_to CHECK (applicable_to IN ('all', 'packages', 'destinations', 'agents', 'users'))
);

CREATE INDEX idx_coupons_code ON coupons(code);
CREATE INDEX idx_coupons_is_active ON coupons(is_active);
CREATE INDEX idx_coupons_valid_from ON coupons(valid_from);
CREATE INDEX idx_coupons_valid_until ON coupons(valid_until);
```

### 36. coupon_usage
Track coupon usage by users.

```sql
CREATE TABLE coupon_usage (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    coupon_id UUID NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    booking_id UUID NOT NULL REFERENCES bookings(id),
    discount_amount DECIMAL(10,2) NOT NULL,
    used_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_coupon_usage_coupon_id ON coupon_usage(coupon_id);
CREATE INDEX idx_coupon_usage_user_id ON coupon_usage(user_id);
CREATE INDEX idx_coupon_usage_booking_id ON coupon_usage(booking_id);

,
    ip_address VARCHAR(45),
    user_agent TEXT,
    request_data JSONB,
    response_data JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_entity_type ON audit_logs(entity_type);
CREATE INDEX idx_audit_logs_entity_id ON audit_logs(entity_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
```

### 38. support_tickets
Customer support tickets.

```sql
CREATE TABLE support_tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_number VARCHAR(50) UNIQUE NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id),
    booking_id UUID REFERENCES bookings(id),
    category VARCHAR(50) NOT NULL,
    priority VARCHAR(50) DEFAULT 'normal',
    subject VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    status VARCHAR(50) DEFAULT 'open',
    assigned_to UUID REFERENCES users(id),
    assigned_at TIMESTAMP,
    resolved_at TIMESTAMP,
    resolution_notes TEXT,
    attachments TEXT[],
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_category CHECK (category IN ('booking', 'payment', 'technical', 'complaint', 'feedback', 'other')),
    CONSTRAINT check_priority CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
    CONSTRAINT check_status CHECK (status IN ('open', 'in_progress', 'waiting_customer', 'resolved', 'closed', 'cancelled'))
);

CREATE INDEX idx_support_tickets_ticket_number ON support_tickets(ticket_number);
CREATE INDEX idx_support_tickets_user_id ON support_tickets(user_id);
CREATE INDEX idx_support_tickets_status ON support_tickets(status);
CREATE INDEX idx_support_tickets_priority ON support_tickets(priority);
CREATE INDEX idx_support_tickets_assigned_to ON support_tickets(assigned_to);
```

### 39. support_ticket_messages
Messages in support tickets.

```sql
CREATE TABLE support_ticket_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id UUID NOT NULL REFERENCES support_tickets(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    message TEXT NOT NULL,
    attachments TEXT[],
    is_internal BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_support_ticket_messages_ticket_id ON support_ticket_messages(ticket_id);
CREATE INDEX idx_support_ticket_messages_user_id ON support_ticket_messages(user_id);
CREATE INDEX idx_support_ticket_messages_created_at ON support_ticket_messages(created_at);
```

### 40. system_settings
System-wide configuration settings.

```sql
CREATE TABLE system_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    setting_key VARCHAR(255) UNIQUE NOT NULL,
    setting_value TEXT NOT NULL,
    setting_type VARCHAR(50) NOT NULL,
    description TEXT,
    is_public BOOLEAN DEFAULT FALSE,
    updated_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_setting_type CHECK (setting_type IN ('string', 'number', 'boolean', 'json', 'array'))
);

CREATE INDEX idx_system_settings_setting_key ON system_settings(setting_key);
CREATE INDEX idx_system_settings_is_public ON system_settings(is_public);
```

## Views

### Popular Destinations View
```sql
CREATE VIEW popular_destinations AS
SELECT 
    d.*,
    COUNT(DISTINCT b.id) as total_bookings,
    AVG(r.overall_rating) as avg_rating,
    COUNT(DISTINCT r.id) as review_count
FROM destinations d
LEFT JOIN packages p ON d.id = p.destination_id
LEFT JOIN bookings b ON p.id = b.package_id
LEFT JOIN reviews r ON p.id = r.package_id
WHERE d.deleted_at IS NULL
GROUP BY d.id
ORDER BY total_bookings DESC, avg_rating DESC;
```

### Agent Performance View
```sql
CREATE VIEW agent_performance AS
SELECT 
    ta.*,
    u.first_name,
    u.last_name,
    u.email,
    COUNT(DISTINCT p.id) as total_packages,
    COUNT(DISTINCT b.id) as total_bookings,
    SUM(b.final_amount) as total_revenue,
    AVG(r.agent_rating) as avg_rating,
    COUNT(DISTINCT r.id) as review_count
FROM travel_agents ta
JOIN users u ON ta.user_id = u.id
LEFT JOIN packages p ON ta.id = p.agent_id
LEFT JOIN bookings b ON p.id = b.package_id
LEFT JOIN reviews r ON ta.id = r.agent_id
GROUP BY ta.id, u.id;
```

### Driver Performance View
```sql
CREATE VIEW driver_performance AS
SELECT 
    d.*,
    u.first_name,
    u.last_name,
    u.email,
    COUNT(DISTINCT t.id) as total_trips,
    SUM(de.net_amount) as total_earnings,
    AVG(r.driver_rating) as avg_rating,
    COUNT(DISTINCT r.id) as review_count
FROM drivers d
JOIN users u ON d.user_id = u.id
LEFT JOIN trips t ON d.id = t.driver_id
LEFT JOIN driver_earnings de ON d.id = de.driver_id
LEFT JOIN reviews r ON d.id = r.driver_id
GROUP BY d.id, u.id;
```

## Triggers

### Update Timestamps Trigger
```sql
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply to all tables with updated_at column
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_bookings_updated_at BEFORE UPDATE ON bookings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Repeat for other tables...
```

### Update Rating Trigger
```sql
CREATE OR REPLACE FUNCTION update_package_rating()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE packages
    SET 
        rating = (SELECT AVG(package_rating) FROM reviews WHERE package_id = NEW.package_id AND status = 'approved'),
        review_count = (SELECT COUNT(*) FROM reviews WHERE package_id = NEW.package_id AND status = 'approved')
    WHERE id = NEW.package_id;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_package_rating_trigger
AFTER INSERT OR UPDATE ON reviews
FOR EACH ROW EXECUTE FUNCTION update_package_rating();
```

### Update Wallet Balance Trigger
```sql
CREATE OR REPLACE FUNCTION update_wallet_balance()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.transaction_type = 'credit' THEN
        NEW.balance_after = NEW.balance_before + NEW.amount;
    ELSE
        NEW.balance_after = NEW.balance_before - NEW.amount;
    END IF;
    
    UPDATE wallets
    SET balance = NEW.balance_after
    WHERE id = NEW.wallet_id;
    
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_wallet_balance_trigger
BEFORE INSERT ON wallet_transactions
FOR EACH ROW EXECUTE FUNCTION update_wallet_balance();
```

## Indexes for Performance

### Full-Text Search Indexes
```sql
-- Destinations search
CREATE INDEX idx_destinations_search ON destinations 
USING GIN(to_tsvector('english', name || ' ' || COALESCE(description, '')));

-- Packages search
CREATE INDEX idx_packages_search ON packages 
USING GIN(to_tsvector('english', title || ' ' || COALESCE(description, '')));

-- Experiences search
CREATE INDEX idx_experiences_search ON experiences 
USING GIN(to_tsvector('english', title || ' ' || COALESCE(content, '')));
```

### Composite Indexes
```sql
-- Booking queries
CREATE INDEX idx_bookings_user_status ON bookings(user_id, booking_status);
CREATE INDEX idx_bookings_agent_status ON bookings(agent_id, booking_status);
CREATE INDEX idx_bookings_date_status ON bookings(travel_start_date, booking_status);

-- Package queries
CREATE INDEX idx_packages_destination_status ON packages(destination_id, availability_status);
CREATE INDEX idx_packages_agent_status ON packages(agent_id, is_active);

-- Review queries
CREATE INDEX idx_reviews_package_status ON reviews(package_id, status);
CREATE INDEX idx_reviews_agent_status ON reviews(agent_id, status);
```

## Database Constraints Summary

### Foreign Key Constraints
- All foreign keys use `ON DELETE CASCADE` or `ON DELETE SET NULL` appropriately
- Referential integrity enforced at database level

### Check Constraints
- Enum-like values enforced via CHECK constraints
- Rating values constrained between 1-5
- Status values limited to predefined options

### Unique Constraints
- Email uniqueness in users table
- Booking number uniqueness
- Vehicle registration number uniqueness
- Coupon code uniqueness

## Data Retention & Archival

### Soft Delete Strategy
- Use `deleted_at` timestamp for soft deletion
- Maintain data integrity for historical records
- Implement cleanup jobs for old soft-deleted records

### Archival Strategy
```sql
-- Archive old bookings (older than 2 years)
CREATE TABLE bookings_archive (LIKE bookings INCLUDING ALL);

-- Archive old audit logs (older than 1 year)
CREATE TABLE audit_logs_archive (LIKE audit_logs INCLUDING ALL);
```

## Backup Strategy

### Daily Backups
- Full database backup daily
- Transaction log backups every hour
- Point-in-time recovery enabled

### Backup Retention
- Daily backups: 30 days
- Weekly backups: 3 months
- Monthly backups: 1 year

## Performance Optimization

### Connection Pooling
- Min connections: 10
- Max connections: 100
- Connection timeout: 30s

### Query Optimization
- Use EXPLAIN ANALYZE for slow queries
- Implement query result caching
- Use materialized views for complex aggregations

### Partitioning Strategy
```sql
-- Partition bookings by year
CREATE TABLE bookings_2026 PARTITION OF bookings
FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');

-- Partition audit_logs by month
CREATE TABLE audit_logs_2026_06 PARTITION OF audit_logs
FOR VALUES FROM ('2026-06-01') TO ('2026-07-01');
```

## Security Considerations

### Row-Level Security (RLS)
```sql
-- Enable RLS on sensitive tables
ALTER TABLE users ENABLE ROW LEVEL SECURITY;

-- Policy: Users can only see their own data
CREATE POLICY user_isolation_policy ON users
    FOR ALL
    TO authenticated_user
    USING (id = current_user_id());
```

### Encryption
- Encrypt sensitive columns (password_hash, bank_details)
- Use pgcrypto extension for encryption
- Implement column-level encryption for PII data

### Access Control
- Separate read-only and read-write database users
- Grant minimal required permissions
- Use connection pooling with authentication

## Migration Strategy

### Version Control
- Use migration tools (golang-migrate, Flyway)
- Sequential migration numbering
- Rollback scripts for each migration

### Migration Best Practices
- Test migrations on staging first
- Backup before migration
- Use transactions for atomic migrations
- Monitor performance impact

## Monitoring & Maintenance

### Database Monitoring
- Query performance monitoring
- Connection pool monitoring
- Disk space monitoring
- Replication lag monitoring

### Regular Maintenance
- VACUUM ANALYZE weekly
- REINDEX monthly
- Update statistics regularly
- Check for bloat

## Estimated Database Size

### Initial Size (Empty Schema)
- ~50 MB

### Projected Growth (1 Year)
- Users: ~100K records = ~50 MB
- Bookings: ~50K records = ~100 MB
- Packages: ~10K records = ~50 MB
- Reviews: ~30K records = ~30 MB
- Experiences: ~20K records = ~100 MB
- Media files (metadata): ~200K records = ~200 MB
- Audit logs: ~1M records = ~500 MB
- Chat messages: ~500K records = ~300 MB

**Total Estimated**: ~1.5 GB (excluding media file storage)

## Scalability Considerations

### Read Replicas
- Implement read replicas for read-heavy operations
- Route read queries to replicas
- Master for writes only

### Sharding Strategy (Future)
- Shard by user_id for user-related tables
- Shard by destination_id for destination-related tables
- Use consistent hashing for distribution

### Caching Strategy
- Cache frequently accessed data in Redis
- Cache duration: 5-60 minutes based on data type
- Invalidate cache on updates

---

**Document Version**: 1.0  
**Last Updated**: 2026-06-13  
**Schema Version**: 1.0.0  
**Total Tables**: 40  
**Total Views**: 3  
**Total Triggers**: 3+
