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

type PackageHandler struct {
	db  *sql.DB
	cfg *config.Config
}

func NewPackageHandler(db *sql.DB, cfg *config.Config) *PackageHandler {
	return &PackageHandler{
		db:  db,
		cfg: cfg,
	}
}

// GetPackages retrieves all packages with optional filters
func (h *PackageHandler) GetPackages(c *gin.Context) {
	destinationID := c.Query("destination_id")
	packageType := c.Query("package_type")
	isFeatured := c.Query("is_featured")
	minPrice := c.Query("min_price")
	maxPrice := c.Query("max_price")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	query := `
		SELECT id, agent_id, destination_id, title, slug, description,
		       duration_days, duration_nights, max_group_size, min_group_size,
		       difficulty_level, package_type, inclusions, exclusions,
		       base_price, discount_percentage, final_price, currency,
		       availability_status, start_date, end_date, booking_deadline,
		       cover_image_url, rating, review_count, booking_count,
		       view_count, is_featured, is_active, created_at, updated_at
		FROM packages
		WHERE deleted_at IS NULL AND is_active = true
	`

	args := []interface{}{}
	argCount := 1

	if destinationID != "" {
		query += " AND destination_id::text = $" + string(rune(argCount+'0'))
		args = append(args, destinationID)
		argCount++
	}

	if packageType != "" {
		query += " AND package_type = $" + string(rune(argCount+'0'))
		args = append(args, packageType)
		argCount++
	}

	if isFeatured == "true" {
		query += " AND is_featured = true"
	}

	if minPrice != "" {
		query += " AND final_price >= $" + string(rune(argCount+'0'))
		args = append(args, minPrice)
		argCount++
	}

	if maxPrice != "" {
		query += " AND final_price <= $" + string(rune(argCount+'0'))
		args = append(args, maxPrice)
		argCount++
	}

	query += " ORDER BY is_featured DESC, rating DESC, booking_count DESC LIMIT $" + string(rune(argCount+'0')) + " OFFSET $" + string(rune(argCount+'1'))
	args = append(args, limit, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	packages := []models.Package{}
	for rows.Next() {
		var pkg models.Package
		err := rows.Scan(
			&pkg.ID, &pkg.AgentID, &pkg.DestinationID, &pkg.Title, &pkg.Slug, &pkg.Description,
			&pkg.DurationDays, &pkg.DurationNights, &pkg.MaxGroupSize, &pkg.MinGroupSize,
			&pkg.DifficultyLevel, &pkg.PackageType, pq.Array(&pkg.Inclusions), pq.Array(&pkg.Exclusions),
			&pkg.BasePrice, &pkg.DiscountPercentage, &pkg.FinalPrice, &pkg.Currency,
			&pkg.AvailabilityStatus, &pkg.StartDate, &pkg.EndDate, &pkg.BookingDeadline,
			&pkg.CoverImageURL, &pkg.Rating, &pkg.ReviewCount, &pkg.BookingCount,
			&pkg.ViewCount, &pkg.IsFeatured, &pkg.IsActive, &pkg.CreatedAt, &pkg.UpdatedAt,
		)
		if err != nil {
			continue
		}
		packages = append(packages, pkg)
	}

	c.JSON(http.StatusOK, gin.H{
		"packages": packages,
		"total":    len(packages),
	})
}

// GetPackage retrieves a single package by ID or slug
func (h *PackageHandler) GetPackage(c *gin.Context) {
	idOrSlug := c.Param("id")

	// Increment view count
	h.db.Exec("UPDATE packages SET view_count = view_count + 1 WHERE (id::text = $1 OR slug = $1)", idOrSlug)

	query := `
		SELECT id, agent_id, destination_id, title, slug, description,
		       duration_days, duration_nights, max_group_size, min_group_size,
		       difficulty_level, package_type, inclusions, exclusions,
		       terms_and_conditions, cancellation_policy,
		       base_price, discount_percentage, final_price, currency,
		       availability_status, start_date, end_date, booking_deadline,
		       cover_image_url, rating, review_count, booking_count,
		       view_count, is_featured, is_active, created_at, updated_at
		FROM packages
		WHERE (id::text = $1 OR slug = $1) AND deleted_at IS NULL
	`

	var pkg models.Package
	err := h.db.QueryRow(query, idOrSlug).Scan(
		&pkg.ID, &pkg.AgentID, &pkg.DestinationID, &pkg.Title, &pkg.Slug, &pkg.Description,
		&pkg.DurationDays, &pkg.DurationNights, &pkg.MaxGroupSize, &pkg.MinGroupSize,
		&pkg.DifficultyLevel, &pkg.PackageType, pq.Array(&pkg.Inclusions), pq.Array(&pkg.Exclusions),
		&pkg.TermsAndConditions, &pkg.CancellationPolicy,
		&pkg.BasePrice, &pkg.DiscountPercentage, &pkg.FinalPrice, &pkg.Currency,
		&pkg.AvailabilityStatus, &pkg.StartDate, &pkg.EndDate, &pkg.BookingDeadline,
		&pkg.CoverImageURL, &pkg.Rating, &pkg.ReviewCount, &pkg.BookingCount,
		&pkg.ViewCount, &pkg.IsFeatured, &pkg.IsActive, &pkg.CreatedAt, &pkg.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Package not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Get itineraries
	itineraries, _ := h.getPackageItineraries(pkg.ID)

	c.JSON(http.StatusOK, gin.H{
		"package":     pkg,
		"itineraries": itineraries,
	})
}

// CreatePackage creates a new package (Agent only)
func (h *PackageHandler) CreatePackage(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	// Check if user is agent
	if userRole != "agent" && userRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only agents can create packages"})
		return
	}

	var req models.CreatePackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get agent_id from travel_agents table
	var agentID string
	err := h.db.QueryRow("SELECT id FROM travel_agents WHERE user_id::text = $1", userID).Scan(&agentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Agent profile not found"})
		return
	}

	// Check if slug already exists
	var exists bool
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM packages WHERE slug = $1)", req.Slug).Scan(&exists)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	if exists {
		c.JSON(http.StatusConflict, gin.H{"error": "Package with this slug already exists"})
		return
	}

	// Calculate final price
	finalPrice := req.BasePrice
	if req.DiscountPercentage > 0 {
		finalPrice = req.BasePrice * (1 - req.DiscountPercentage/100)
	}

	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO packages (
			id, agent_id, destination_id, title, slug, description,
			duration_days, duration_nights, max_group_size, min_group_size,
			difficulty_level, package_type, inclusions, exclusions,
			terms_and_conditions, cancellation_policy,
			base_price, discount_percentage, final_price, currency,
			start_date, end_date, booking_deadline, cover_image_url,
			is_featured, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27)
		RETURNING id, agent_id, destination_id, title, slug, description,
		          duration_days, duration_nights, max_group_size, min_group_size,
		          difficulty_level, package_type, inclusions, exclusions,
		          base_price, discount_percentage, final_price, currency,
		          availability_status, rating, review_count, booking_count,
		          view_count, is_featured, is_active, created_at, updated_at
	`

	var pkg models.Package
	err = h.db.QueryRow(
		query,
		id, agentID, req.DestinationID, req.Title, req.Slug, req.Description,
		req.DurationDays, req.DurationNights, req.MaxGroupSize, req.MinGroupSize,
		req.DifficultyLevel, req.PackageType, pq.Array(req.Inclusions), pq.Array(req.Exclusions),
		req.TermsAndConditions, req.CancellationPolicy,
		req.BasePrice, req.DiscountPercentage, finalPrice, req.Currency,
		req.StartDate, req.EndDate, req.BookingDeadline, req.CoverImageURL,
		req.IsFeatured, now, now,
	).Scan(
		&pkg.ID, &pkg.AgentID, &pkg.DestinationID, &pkg.Title, &pkg.Slug, &pkg.Description,
		&pkg.DurationDays, &pkg.DurationNights, &pkg.MaxGroupSize, &pkg.MinGroupSize,
		&pkg.DifficultyLevel, &pkg.PackageType, pq.Array(&pkg.Inclusions), pq.Array(&pkg.Exclusions),
		&pkg.BasePrice, &pkg.DiscountPercentage, &pkg.FinalPrice, &pkg.Currency,
		&pkg.AvailabilityStatus, &pkg.Rating, &pkg.ReviewCount, &pkg.BookingCount,
		&pkg.ViewCount, &pkg.IsFeatured, &pkg.IsActive, &pkg.CreatedAt, &pkg.UpdatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating package"})
		return
	}

	c.JSON(http.StatusCreated, pkg)
}

// UpdatePackage updates an existing package
func (h *PackageHandler) UpdatePackage(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	id := c.Param("id")

	// Check ownership for agents
	if userRole == "agent" {
		var agentID string
		err := h.db.QueryRow("SELECT agent_id FROM packages WHERE id::text = $1", id).Scan(&agentID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Package not found"})
			return
		}

		var ownerUserID string
		err = h.db.QueryRow("SELECT user_id FROM travel_agents WHERE id::text = $1", agentID).Scan(&ownerUserID)
		if err != nil || ownerUserID != userID.(string) {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only update your own packages"})
			return
		}
	} else if userRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only agents and admins can update packages"})
		return
	}

	var req models.UpdatePackageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Calculate final price if base price or discount changed
	finalPrice := req.BasePrice
	if req.DiscountPercentage > 0 {
		finalPrice = req.BasePrice * (1 - req.DiscountPercentage/100)
	}

	query := `
		UPDATE packages SET
			title = COALESCE(NULLIF($1, ''), title),
			description = COALESCE(NULLIF($2, ''), description),
			base_price = COALESCE(NULLIF($3, 0), base_price),
			discount_percentage = $4,
			final_price = $5,
			availability_status = COALESCE(NULLIF($6, ''), availability_status),
			is_featured = $7,
			is_active = $8,
			updated_at = $9
		WHERE id::text = $10 AND deleted_at IS NULL
		RETURNING id, agent_id, destination_id, title, slug, description,
		          duration_days, duration_nights, max_group_size, min_group_size,
		          difficulty_level, package_type, inclusions, exclusions,
		          base_price, discount_percentage, final_price, currency,
		          availability_status, rating, review_count, booking_count,
		          view_count, is_featured, is_active, created_at, updated_at
	`

	var pkg models.Package
	err := h.db.QueryRow(
		query,
		req.Title, req.Description, req.BasePrice, req.DiscountPercentage, finalPrice,
		req.AvailabilityStatus, req.IsFeatured, req.IsActive, time.Now(), id,
	).Scan(
		&pkg.ID, &pkg.AgentID, &pkg.DestinationID, &pkg.Title, &pkg.Slug, &pkg.Description,
		&pkg.DurationDays, &pkg.DurationNights, &pkg.MaxGroupSize, &pkg.MinGroupSize,
		&pkg.DifficultyLevel, &pkg.PackageType, pq.Array(&pkg.Inclusions), pq.Array(&pkg.Exclusions),
		&pkg.BasePrice, &pkg.DiscountPercentage, &pkg.FinalPrice, &pkg.Currency,
		&pkg.AvailabilityStatus, &pkg.Rating, &pkg.ReviewCount, &pkg.BookingCount,
		&pkg.ViewCount, &pkg.IsFeatured, &pkg.IsActive, &pkg.CreatedAt, &pkg.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Package not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating package"})
		return
	}

	c.JSON(http.StatusOK, pkg)
}

// DeletePackage soft deletes a package
func (h *PackageHandler) DeletePackage(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	id := c.Param("id")

	// Check ownership for agents
	if userRole == "agent" {
		var agentID string
		err := h.db.QueryRow("SELECT agent_id FROM packages WHERE id::text = $1", id).Scan(&agentID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Package not found"})
			return
		}

		var ownerUserID string
		err = h.db.QueryRow("SELECT user_id FROM travel_agents WHERE id::text = $1", agentID).Scan(&ownerUserID)
		if err != nil || ownerUserID != userID.(string) {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only delete your own packages"})
			return
		}
	} else if userRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only agents and admins can delete packages"})
		return
	}

	query := `UPDATE packages SET deleted_at = $1 WHERE id::text = $2 AND deleted_at IS NULL`
	result, err := h.db.Exec(query, time.Now(), id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error deleting package"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Package not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Package deleted successfully"})
}

// AddItinerary adds an itinerary day to a package
func (h *PackageHandler) AddItinerary(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	packageID := c.Param("id")

	// Check ownership for agents
	if userRole == "agent" {
		var agentID string
		err := h.db.QueryRow("SELECT agent_id FROM packages WHERE id::text = $1", packageID).Scan(&agentID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Package not found"})
			return
		}

		var ownerUserID string
		err = h.db.QueryRow("SELECT user_id FROM travel_agents WHERE id::text = $1", agentID).Scan(&ownerUserID)
		if err != nil || ownerUserID != userID.(string) {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only add itineraries to your own packages"})
			return
		}
	} else if userRole != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only agents and admins can add itineraries"})
		return
	}

	var req models.CreateItineraryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO package_itineraries (
			id, package_id, day_number, title, description, activities,
			meals_included, accommodation_type, location, start_time, end_time,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, package_id, day_number, title, description, activities,
		          meals_included, accommodation_type, location, start_time, end_time,
		          display_order, created_at, updated_at
	`

	var itinerary models.PackageItinerary
	err := h.db.QueryRow(
		query,
		id, packageID, req.DayNumber, req.Title, req.Description, pq.Array(req.Activities),
		pq.Array(req.MealsIncluded), req.AccommodationType, req.Location, req.StartTime, req.EndTime,
		now, now,
	).Scan(
		&itinerary.ID, &itinerary.PackageID, &itinerary.DayNumber, &itinerary.Title,
		&itinerary.Description, pq.Array(&itinerary.Activities), pq.Array(&itinerary.MealsIncluded),
		&itinerary.AccommodationType, &itinerary.Location, &itinerary.StartTime, &itinerary.EndTime,
		&itinerary.DisplayOrder, &itinerary.CreatedAt, &itinerary.UpdatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error adding itinerary"})
		return
	}

	c.JSON(http.StatusCreated, itinerary)
}

// Helper function to get package itineraries
func (h *PackageHandler) getPackageItineraries(packageID string) ([]models.PackageItinerary, error) {
	query := `
		SELECT id, package_id, day_number, title, description, activities,
		       meals_included, accommodation_type, location, start_time, end_time,
		       display_order, created_at, updated_at
		FROM package_itineraries
		WHERE package_id::text = $1
		ORDER BY day_number ASC
	`

	rows, err := h.db.Query(query, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	itineraries := []models.PackageItinerary{}
	for rows.Next() {
		var itinerary models.PackageItinerary
		err := rows.Scan(
			&itinerary.ID, &itinerary.PackageID, &itinerary.DayNumber, &itinerary.Title,
			&itinerary.Description, pq.Array(&itinerary.Activities), pq.Array(&itinerary.MealsIncluded),
			&itinerary.AccommodationType, &itinerary.Location, &itinerary.StartTime, &itinerary.EndTime,
			&itinerary.DisplayOrder, &itinerary.CreatedAt, &itinerary.UpdatedAt,
		)
		if err != nil {
			continue
		}
		itineraries = append(itineraries, itinerary)
	}

	return itineraries, nil
}

// Made with Bob