package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/travelista/api/internal/config"
	"github.com/travelista/api/internal/models"
)

type DestinationHandler struct {
	db  *sql.DB
	cfg *config.Config
}

func NewDestinationHandler(db *sql.DB, cfg *config.Config) *DestinationHandler {
	return &DestinationHandler{
		db:  db,
		cfg: cfg,
	}
}

// GetDestinations retrieves all destinations with optional filters
func (h *DestinationHandler) GetDestinations(c *gin.Context) {
	country := c.Query("country")
	isFeatured := c.Query("is_featured")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	query := `
		SELECT id, name, slug, description, country, state, city, 
		       latitude, longitude, timezone, currency, language,
		       best_time_to_visit, popular_activities, nearby_attractions,
		       cover_image_url, gallery_urls, rating, review_count,
		       popularity_score, is_featured, is_active, created_at, updated_at
		FROM destinations
		WHERE deleted_at IS NULL AND is_active = true
	`

	args := []interface{}{}
	argCount := 1

	if country != "" {
		query += " AND country = $" + string(rune(argCount+'0'))
		args = append(args, country)
		argCount++
	}

	if isFeatured == "true" {
		query += " AND is_featured = true"
	}

	query += " ORDER BY popularity_score DESC, rating DESC LIMIT $" + string(rune(argCount+'0')) + " OFFSET $" + string(rune(argCount+'1'))
	args = append(args, limit, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	destinations := []models.Destination{}
	for rows.Next() {
		var dest models.Destination
		err := rows.Scan(
			&dest.ID, &dest.Name, &dest.Slug, &dest.Description,
			&dest.Country, &dest.State, &dest.City, &dest.Latitude, &dest.Longitude,
			&dest.Timezone, &dest.Currency, &dest.Language, &dest.BestTimeToVisit,
			pq.Array(&dest.PopularActivities), pq.Array(&dest.NearbyAttractions),
			&dest.CoverImageURL, pq.Array(&dest.GalleryURLs), &dest.Rating, &dest.ReviewCount,
			&dest.PopularityScore, &dest.IsFeatured, &dest.IsActive, &dest.CreatedAt, &dest.UpdatedAt,
		)
		if err != nil {
			continue
		}
		destinations = append(destinations, dest)
	}

	c.JSON(http.StatusOK, gin.H{
		"destinations": destinations,
		"total":        len(destinations),
	})
}

// GetDestination retrieves a single destination by ID or slug
func (h *DestinationHandler) GetDestination(c *gin.Context) {
	idOrSlug := c.Param("id")

	query := `
		SELECT id, name, slug, description, country, state, city, 
		       latitude, longitude, timezone, currency, language,
		       best_time_to_visit, popular_activities, nearby_attractions,
		       cover_image_url, gallery_urls, rating, review_count,
		       popularity_score, is_featured, is_active, created_by,
		       created_at, updated_at
		FROM destinations
		WHERE (id::text = $1 OR slug = $1) AND deleted_at IS NULL
	`

	var dest models.Destination
	err := h.db.QueryRow(query, idOrSlug).Scan(
		&dest.ID, &dest.Name, &dest.Slug, &dest.Description,
		&dest.Country, &dest.State, &dest.City, &dest.Latitude, &dest.Longitude,
		&dest.Timezone, &dest.Currency, &dest.Language, &dest.BestTimeToVisit,
		pq.Array(&dest.PopularActivities), pq.Array(&dest.NearbyAttractions),
		&dest.CoverImageURL, pq.Array(&dest.GalleryURLs), &dest.Rating, &dest.ReviewCount,
		&dest.PopularityScore, &dest.IsFeatured, &dest.IsActive, &dest.CreatedBy,
		&dest.CreatedAt, &dest.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Destination not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, dest)
}

// CreateDestination creates a new destination (Admin/Agent only)
func (h *DestinationHandler) CreateDestination(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	// Check if user is admin or agent
	if userRole != "admin" && userRole != "agent" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only admins and agents can create destinations"})
		return
	}

	var req models.CreateDestinationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if slug already exists
	var exists bool
	err := h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM destinations WHERE slug = $1)", req.Slug).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "Destination with this slug already exists"})
		return
	}

	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO destinations (
			id, name, slug, description, country, state, city,
			latitude, longitude, timezone, currency, language,
			best_time_to_visit, popular_activities, nearby_attractions,
			cover_image_url, gallery_urls, is_featured, created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		RETURNING id, name, slug, description, country, state, city, 
		          latitude, longitude, timezone, currency, language,
		          best_time_to_visit, popular_activities, nearby_attractions,
		          cover_image_url, gallery_urls, rating, review_count,
		          popularity_score, is_featured, is_active, created_by,
		          created_at, updated_at
	`

	var dest models.Destination
	err = h.db.QueryRow(
		query,
		id, req.Name, req.Slug, req.Description, req.Country, req.State, req.City,
		req.Latitude, req.Longitude, req.Timezone, req.Currency, req.Language,
		req.BestTimeToVisit, pq.Array(req.PopularActivities), pq.Array(req.NearbyAttractions),
		req.CoverImageURL, pq.Array(req.GalleryURLs), req.IsFeatured, userID, now, now,
	).Scan(
		&dest.ID, &dest.Name, &dest.Slug, &dest.Description,
		&dest.Country, &dest.State, &dest.City, &dest.Latitude, &dest.Longitude,
		&dest.Timezone, &dest.Currency, &dest.Language, &dest.BestTimeToVisit,
		pq.Array(&dest.PopularActivities), pq.Array(&dest.NearbyAttractions),
		&dest.CoverImageURL, pq.Array(&dest.GalleryURLs), &dest.Rating, &dest.ReviewCount,
		&dest.PopularityScore, &dest.IsFeatured, &dest.IsActive, &dest.CreatedBy,
		&dest.CreatedAt, &dest.UpdatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating destination"})
		return
	}

	c.JSON(http.StatusCreated, dest)
}

// UpdateDestination updates an existing destination
func (h *DestinationHandler) UpdateDestination(c *gin.Context) {
	userRole, _ := c.Get("userRole")

	// Check if user is admin or agent
	if userRole != "admin" && userRole != "agent" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only admins and agents can update destinations"})
		return
	}

	id := c.Param("id")

	var req models.UpdateDestinationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `
		UPDATE destinations SET
			name = COALESCE(NULLIF($1, ''), name),
			description = COALESCE(NULLIF($2, ''), description),
			state = COALESCE(NULLIF($3, ''), state),
			city = COALESCE(NULLIF($4, ''), city),
			timezone = COALESCE(NULLIF($5, ''), timezone),
			currency = COALESCE(NULLIF($6, ''), currency),
			language = COALESCE(NULLIF($7, ''), language),
			best_time_to_visit = COALESCE(NULLIF($8, ''), best_time_to_visit),
			cover_image_url = COALESCE(NULLIF($9, ''), cover_image_url),
			is_featured = $10,
			is_active = $11,
			updated_at = $12
		WHERE id::text = $13 AND deleted_at IS NULL
		RETURNING id, name, slug, description, country, state, city, 
		          latitude, longitude, timezone, currency, language,
		          best_time_to_visit, popular_activities, nearby_attractions,
		          cover_image_url, gallery_urls, rating, review_count,
		          popularity_score, is_featured, is_active, created_by,
		          created_at, updated_at
	`

	var dest models.Destination
	err := h.db.QueryRow(
		query,
		req.Name, req.Description, req.State, req.City, req.Timezone,
		req.Currency, req.Language, req.BestTimeToVisit, req.CoverImageURL,
		req.IsFeatured, req.IsActive, time.Now(), id,
	).Scan(
		&dest.ID, &dest.Name, &dest.Slug, &dest.Description,
		&dest.Country, &dest.State, &dest.City, &dest.Latitude, &dest.Longitude,
		&dest.Timezone, &dest.Currency, &dest.Language, &dest.BestTimeToVisit,
		pq.Array(&dest.PopularActivities), pq.Array(&dest.NearbyAttractions),
		&dest.CoverImageURL, pq.Array(&dest.GalleryURLs), &dest.Rating, &dest.ReviewCount,
		&dest.PopularityScore, &dest.IsFeatured, &dest.IsActive, &dest.CreatedBy,
		&dest.CreatedAt, &dest.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Destination not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating destination"})
		return
	}

	c.JSON(http.StatusOK, dest)
}

// DeleteDestination soft deletes a destination
func (h *DestinationHandler) DeleteDestination(c *gin.Context) {
	userRole, _ := c.Get("userRole")

	// Only admins can delete destinations
	if userRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only admins can delete destinations"})
		return
	}

	id := c.Param("id")

	query := `UPDATE destinations SET deleted_at = $1 WHERE id::text = $2 AND deleted_at IS NULL`
	result, err := h.db.Exec(query, time.Now(), id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting destination"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Destination not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Destination deleted successfully"})
}

// Made with Bob