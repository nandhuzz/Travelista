package models

import (
	"time"
)

type Package struct {
	ID                 string    `json:"id"`
	AgentID            string    `json:"agent_id"`
	DestinationID      string    `json:"destination_id"`
	Title              string    `json:"title"`
	Slug               string    `json:"slug"`
	Description        string    `json:"description"`
	DurationDays       int       `json:"duration_days"`
	DurationNights     int       `json:"duration_nights"`
	MaxGroupSize       int       `json:"max_group_size"`
	MinGroupSize       int       `json:"min_group_size"`
	DifficultyLevel    string    `json:"difficulty_level"`
	PackageType        string    `json:"package_type"`
	Inclusions         []string  `json:"inclusions"`
	Exclusions         []string  `json:"exclusions"`
	TermsAndConditions string    `json:"terms_and_conditions"`
	CancellationPolicy string    `json:"cancellation_policy"`
	BasePrice          float64   `json:"base_price"`
	DiscountPercentage float64   `json:"discount_percentage"`
	FinalPrice         float64   `json:"final_price"`
	Currency           string    `json:"currency"`
	AvailabilityStatus string    `json:"availability_status"`
	StartDate          *time.Time `json:"start_date,omitempty"`
	EndDate            *time.Time `json:"end_date,omitempty"`
	BookingDeadline    *time.Time `json:"booking_deadline,omitempty"`
	CoverImageURL      string    `json:"cover_image_url"`
	Rating             float64   `json:"rating"`
	ReviewCount        int       `json:"review_count"`
	BookingCount       int       `json:"booking_count"`
	ViewCount          int       `json:"view_count"`
	IsFeatured         bool      `json:"is_featured"`
	IsActive           bool      `json:"is_active"`
	Metadata           string    `json:"metadata"` // JSONB stored as string
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	DeletedAt          *time.Time `json:"deleted_at,omitempty"`
}

type CreatePackageRequest struct {
	DestinationID      string    `json:"destination_id" binding:"required"`
	Title              string    `json:"title" binding:"required"`
	Slug               string    `json:"slug" binding:"required"`
	Description        string    `json:"description" binding:"required"`
	DurationDays       int       `json:"duration_days" binding:"required,min=1"`
	DurationNights     int       `json:"duration_nights" binding:"required,min=0"`
	MaxGroupSize       int       `json:"max_group_size"`
	MinGroupSize       int       `json:"min_group_size"`
	DifficultyLevel    string    `json:"difficulty_level"`
	PackageType        string    `json:"package_type" binding:"required"`
	Inclusions         []string  `json:"inclusions"`
	Exclusions         []string  `json:"exclusions"`
	TermsAndConditions string    `json:"terms_and_conditions"`
	CancellationPolicy string    `json:"cancellation_policy"`
	BasePrice          float64   `json:"base_price" binding:"required,min=0"`
	DiscountPercentage float64   `json:"discount_percentage"`
	Currency           string    `json:"currency"`
	StartDate          *time.Time `json:"start_date"`
	EndDate            *time.Time `json:"end_date"`
	BookingDeadline    *time.Time `json:"booking_deadline"`
	CoverImageURL      string    `json:"cover_image_url"`
	IsFeatured         bool      `json:"is_featured"`
}

type UpdatePackageRequest struct {
	Title              string    `json:"title"`
	Description        string    `json:"description"`
	DurationDays       int       `json:"duration_days"`
	DurationNights     int       `json:"duration_nights"`
	MaxGroupSize       int       `json:"max_group_size"`
	MinGroupSize       int       `json:"min_group_size"`
	DifficultyLevel    string    `json:"difficulty_level"`
	PackageType        string    `json:"package_type"`
	Inclusions         []string  `json:"inclusions"`
	Exclusions         []string  `json:"exclusions"`
	TermsAndConditions string    `json:"terms_and_conditions"`
	CancellationPolicy string    `json:"cancellation_policy"`
	BasePrice          float64   `json:"base_price"`
	DiscountPercentage float64   `json:"discount_percentage"`
	Currency           string    `json:"currency"`
	AvailabilityStatus string    `json:"availability_status"`
	StartDate          *time.Time `json:"start_date"`
	EndDate            *time.Time `json:"end_date"`
	BookingDeadline    *time.Time `json:"booking_deadline"`
	CoverImageURL      string    `json:"cover_image_url"`
	IsFeatured         bool      `json:"is_featured"`
	IsActive           bool      `json:"is_active"`
}

type PackageItinerary struct {
	ID                string    `json:"id"`
	PackageID         string    `json:"package_id"`
	DayNumber         int       `json:"day_number"`
	Title             string    `json:"title"`
	Description       string    `json:"description"`
	Activities        []string  `json:"activities"`
	MealsIncluded     []string  `json:"meals_included"`
	AccommodationType string    `json:"accommodation_type"`
	Location          string    `json:"location"`
	StartTime         string    `json:"start_time"`
	EndTime           string    `json:"end_time"`
	DisplayOrder      int       `json:"display_order"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type CreateItineraryRequest struct {
	DayNumber         int      `json:"day_number" binding:"required,min=1"`
	Title             string   `json:"title" binding:"required"`
	Description       string   `json:"description" binding:"required"`
	Activities        []string `json:"activities"`
	MealsIncluded     []string `json:"meals_included"`
	AccommodationType string   `json:"accommodation_type"`
	Location          string   `json:"location"`
	StartTime         string   `json:"start_time"`
	EndTime           string   `json:"end_time"`
}

type PackageMedia struct {
	ID           string    `json:"id"`
	PackageID    string    `json:"package_id"`
	MediaType    string    `json:"media_type"`
	URL          string    `json:"url"`
	ThumbnailURL string    `json:"thumbnail_url"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	DisplayOrder int       `json:"display_order"`
	UploadedBy   string    `json:"uploaded_by"`
	CreatedAt    time.Time `json:"created_at"`
}

// Made with Bob