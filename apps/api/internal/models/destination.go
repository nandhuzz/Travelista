package models

import (
	"time"
)

type Destination struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	Slug                string    `json:"slug"`
	Description         string    `json:"description"`
	Country             string    `json:"country"`
	State               string    `json:"state"`
	City                string    `json:"city"`
	Latitude            float64   `json:"latitude"`
	Longitude           float64   `json:"longitude"`
	Timezone            string    `json:"timezone"`
	Currency            string    `json:"currency"`
	Language            string    `json:"language"`
	BestTimeToVisit     string    `json:"best_time_to_visit"`
	AverageTemperature  string    `json:"average_temperature"` // JSONB stored as string
	PopularActivities   []string  `json:"popular_activities"`
	NearbyAttractions   []string  `json:"nearby_attractions"`
	CoverImageURL       string    `json:"cover_image_url"`
	GalleryURLs         []string  `json:"gallery_urls"`
	Rating              float64   `json:"rating"`
	ReviewCount         int       `json:"review_count"`
	PopularityScore     int       `json:"popularity_score"`
	IsFeatured          bool      `json:"is_featured"`
	IsActive            bool      `json:"is_active"`
	Metadata            string    `json:"metadata"` // JSONB stored as string
	CreatedBy           string    `json:"created_by"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
	DeletedAt           *time.Time `json:"deleted_at,omitempty"`
}

type CreateDestinationRequest struct {
	Name              string   `json:"name" binding:"required"`
	Slug              string   `json:"slug" binding:"required"`
	Description       string   `json:"description" binding:"required"`
	Country           string   `json:"country" binding:"required"`
	State             string   `json:"state"`
	City              string   `json:"city"`
	Latitude          float64  `json:"latitude"`
	Longitude         float64  `json:"longitude"`
	Timezone          string   `json:"timezone"`
	Currency          string   `json:"currency"`
	Language          string   `json:"language"`
	BestTimeToVisit   string   `json:"best_time_to_visit"`
	PopularActivities []string `json:"popular_activities"`
	NearbyAttractions []string `json:"nearby_attractions"`
	CoverImageURL     string   `json:"cover_image_url"`
	GalleryURLs       []string `json:"gallery_urls"`
	IsFeatured        bool     `json:"is_featured"`
}

type UpdateDestinationRequest struct {
	Name              string   `json:"name"`
	Description       string   `json:"description"`
	State             string   `json:"state"`
	City              string   `json:"city"`
	Latitude          float64  `json:"latitude"`
	Longitude         float64  `json:"longitude"`
	Timezone          string   `json:"timezone"`
	Currency          string   `json:"currency"`
	Language          string   `json:"language"`
	BestTimeToVisit   string   `json:"best_time_to_visit"`
	PopularActivities []string `json:"popular_activities"`
	NearbyAttractions []string `json:"nearby_attractions"`
	CoverImageURL     string   `json:"cover_image_url"`
	GalleryURLs       []string `json:"gallery_urls"`
	IsFeatured        bool     `json:"is_featured"`
	IsActive          bool     `json:"is_active"`
}

type DestinationMedia struct {
	ID            string    `json:"id"`
	DestinationID string    `json:"destination_id"`
	MediaType     string    `json:"media_type"`
	URL           string    `json:"url"`
	ThumbnailURL  string    `json:"thumbnail_url"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	DisplayOrder  int       `json:"display_order"`
	UploadedBy    string    `json:"uploaded_by"`
	CreatedAt     time.Time `json:"created_at"`
}

// Made with Bob