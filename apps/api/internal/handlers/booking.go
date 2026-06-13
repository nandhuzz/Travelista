package handlers

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/travelista/api/internal/config"
	"github.com/travelista/api/internal/models"
)

type BookingHandler struct {
	db  *sql.DB
	cfg *config.Config
}

func NewBookingHandler(db *sql.DB, cfg *config.Config) *BookingHandler {
	return &BookingHandler{
		db:  db,
		cfg: cfg,
	}
}

// CreateBooking creates a new booking
func (h *BookingHandler) CreateBooking(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req models.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate number of travelers matches travelers array
	if len(req.Travelers) != req.NumberOfTravelers {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Number of travelers does not match travelers data"})
		return
	}

	// Get package details
	var pkg models.Package
	var agentID string
	err := h.db.QueryRow(`
		SELECT id, agent_id, final_price, currency, availability_status
		FROM packages WHERE id::text = $1 AND deleted_at IS NULL AND is_active = true
	`, req.PackageID).Scan(&pkg.ID, &agentID, &pkg.FinalPrice, &pkg.Currency, &pkg.AvailabilityStatus)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Package not found or not available"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if pkg.AvailabilityStatus != "available" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Package is not available for booking"})
		return
	}

	// Calculate amounts
	totalAmount := pkg.FinalPrice * float64(req.NumberOfTravelers)
	taxAmount := totalAmount * 0.18 // 18% GST
	finalAmount := totalAmount + taxAmount

	// Generate booking number
	bookingNumber := fmt.Sprintf("BK%d%s", time.Now().Unix(), uuid.New().String()[:8])

	// Start transaction
	tx, err := h.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction error"})
		return
	}
	defer tx.Rollback()

	// Create booking
	bookingID := uuid.New().String()
	now := time.Now()

	bookingQuery := `
		INSERT INTO bookings (
			id, booking_number, user_id, package_id, agent_id,
			booking_date, travel_start_date, travel_end_date,
			number_of_travelers, total_amount, discount_amount,
			tax_amount, final_amount, currency, payment_status,
			booking_status, special_requests, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
		RETURNING id, booking_number, user_id, package_id, agent_id,
		          booking_date, travel_start_date, travel_end_date,
		          number_of_travelers, total_amount, discount_amount,
		          tax_amount, final_amount, currency, payment_status,
		          booking_status, special_requests, created_at, updated_at
	`

	var booking models.Booking
	err = tx.QueryRow(
		bookingQuery,
		bookingID, bookingNumber, userID, req.PackageID, agentID,
		now, req.TravelStartDate, req.TravelEndDate,
		req.NumberOfTravelers, totalAmount, 0.0,
		taxAmount, finalAmount, pkg.Currency, "pending",
		"pending", req.SpecialRequests, now, now,
	).Scan(
		&booking.ID, &booking.BookingNumber, &booking.UserID, &booking.PackageID, &booking.AgentID,
		&booking.BookingDate, &booking.TravelStartDate, &booking.TravelEndDate,
		&booking.NumberOfTravelers, &booking.TotalAmount, &booking.DiscountAmount,
		&booking.TaxAmount, &booking.FinalAmount, &booking.Currency, &booking.PaymentStatus,
		&booking.BookingStatus, &booking.SpecialRequests, &booking.CreatedAt, &booking.UpdatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating booking"})
		return
	}

	// Add travelers
	travelers := []models.BookingTraveler{}
	for _, travelerReq := range req.Travelers {
		travelerID := uuid.New().String()

		travelerQuery := `
			INSERT INTO booking_travelers (
				id, booking_id, first_name, last_name, date_of_birth,
				gender, id_type, id_number, nationality, passport_number,
				passport_expiry, emergency_contact, special_requirements,
				created_at, updated_at
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
			RETURNING id, booking_id, first_name, last_name, gender,
			          nationality, created_at, updated_at
		`

		var traveler models.BookingTraveler
		var dob, passportExpiry *time.Time
		if travelerReq.DateOfBirth != "" {
			t, _ := time.Parse("2006-01-02", travelerReq.DateOfBirth)
			dob = &t
		}
		if travelerReq.PassportExpiry != "" {
			t, _ := time.Parse("2006-01-02", travelerReq.PassportExpiry)
			passportExpiry = &t
		}

		err = tx.QueryRow(
			travelerQuery,
			travelerID, bookingID, travelerReq.FirstName, travelerReq.LastName, dob,
			travelerReq.Gender, travelerReq.IDType, travelerReq.IDNumber, travelerReq.Nationality,
			travelerReq.PassportNumber, passportExpiry, travelerReq.EmergencyContact,
			travelerReq.SpecialRequirements, now, now,
		).Scan(
			&traveler.ID, &traveler.BookingID, &traveler.FirstName, &traveler.LastName,
			&traveler.Gender, &traveler.Nationality, &traveler.CreatedAt, &traveler.UpdatedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error adding traveler"})
			return
		}

		travelers = append(travelers, traveler)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction commit error"})
		return
	}

	// Update package booking count
	h.db.Exec("UPDATE packages SET booking_count = booking_count + 1 WHERE id::text = $1", req.PackageID)

	c.JSON(http.StatusCreated, gin.H{
		"booking":   booking,
		"travelers": travelers,
	})
}

// GetBookings retrieves all bookings for the current user
func (h *BookingHandler) GetBookings(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")

	status := c.Query("status")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	query := `
		SELECT b.id, b.booking_number, b.user_id, b.package_id, b.agent_id,
		       b.booking_date, b.travel_start_date, b.travel_end_date,
		       b.number_of_travelers, b.total_amount, b.discount_amount,
		       b.tax_amount, b.final_amount, b.currency, b.payment_status,
		       b.booking_status, b.special_requests, b.created_at, b.updated_at,
		       p.title as package_title, p.cover_image_url
		FROM bookings b
		LEFT JOIN packages p ON b.package_id = p.id
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 1

	// Filter by user role
	if userRole == "user" {
		query += " AND b.user_id::text = $" + string(rune(argCount+'0'))
		args = append(args, userID)
		argCount++
	} else if userRole == "agent" {
		// Get agent_id from travel_agents table
		var agentID string
		h.db.QueryRow("SELECT id FROM travel_agents WHERE user_id::text = $1", userID).Scan(&agentID)
		query += " AND b.agent_id::text = $" + string(rune(argCount+'0'))
		args = append(args, agentID)
		argCount++
	}

	if status != "" {
		query += " AND b.booking_status = $" + string(rune(argCount+'0'))
		args = append(args, status)
		argCount++
	}

	query += " ORDER BY b.created_at DESC LIMIT $" + string(rune(argCount+'0')) + " OFFSET $" + string(rune(argCount+'1'))
	args = append(args, limit, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	bookings := []map[string]interface{}{}
	for rows.Next() {
		var booking models.Booking
		var packageTitle, coverImageURL string

		err := rows.Scan(
			&booking.ID, &booking.BookingNumber, &booking.UserID, &booking.PackageID, &booking.AgentID,
			&booking.BookingDate, &booking.TravelStartDate, &booking.TravelEndDate,
			&booking.NumberOfTravelers, &booking.TotalAmount, &booking.DiscountAmount,
			&booking.TaxAmount, &booking.FinalAmount, &booking.Currency, &booking.PaymentStatus,
			&booking.BookingStatus, &booking.SpecialRequests, &booking.CreatedAt, &booking.UpdatedAt,
			&packageTitle, &coverImageURL,
		)
		if err != nil {
			continue
		}

		bookings = append(bookings, map[string]interface{}{
			"booking":       booking,
			"package_title": packageTitle,
			"cover_image":   coverImageURL,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"bookings": bookings,
		"total":    len(bookings),
	})
}

// GetBooking retrieves a single booking by ID
func (h *BookingHandler) GetBooking(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")
	bookingID := c.Param("id")

	query := `
		SELECT id, booking_number, user_id, package_id, agent_id,
		       booking_date, travel_start_date, travel_end_date,
		       number_of_travelers, total_amount, discount_amount,
		       tax_amount, final_amount, currency, payment_status,
		       booking_status, special_requests, cancellation_reason,
		       cancelled_at, refund_amount, refund_status,
		       created_at, updated_at
		FROM bookings
		WHERE id::text = $1
	`

	var booking models.Booking
	err := h.db.QueryRow(query, bookingID).Scan(
		&booking.ID, &booking.BookingNumber, &booking.UserID, &booking.PackageID, &booking.AgentID,
		&booking.BookingDate, &booking.TravelStartDate, &booking.TravelEndDate,
		&booking.NumberOfTravelers, &booking.TotalAmount, &booking.DiscountAmount,
		&booking.TaxAmount, &booking.FinalAmount, &booking.Currency, &booking.PaymentStatus,
		&booking.BookingStatus, &booking.SpecialRequests, &booking.CancellationReason,
		&booking.CancelledAt, &booking.RefundAmount, &booking.RefundStatus,
		&booking.CreatedAt, &booking.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check access permissions
	if userRole == "user" && booking.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Get travelers
	travelers, _ := h.getBookingTravelers(bookingID)

	// Get payments
	payments, _ := h.getBookingPayments(bookingID)

	c.JSON(http.StatusOK, gin.H{
		"booking":   booking,
		"travelers": travelers,
		"payments":  payments,
	})
}

// UpdateBookingStatus updates the booking status
func (h *BookingHandler) UpdateBookingStatus(c *gin.Context) {
	userID, _ := c.Get("userID")
	userRole, _ := c.Get("userRole")
	bookingID := c.Param("id")

	var req models.UpdateBookingStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get booking details
	var booking models.Booking
	err := h.db.QueryRow(`
		SELECT id, user_id, agent_id, booking_status, payment_status
		FROM bookings WHERE id::text = $1
	`, bookingID).Scan(&booking.ID, &booking.UserID, &booking.AgentID, &booking.BookingStatus, &booking.PaymentStatus)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	// Check permissions
	canUpdate := false
	if userRole == "admin" {
		canUpdate = true
	} else if userRole == "agent" {
		var agentUserID string
		h.db.QueryRow("SELECT user_id FROM travel_agents WHERE id::text = $1", booking.AgentID).Scan(&agentUserID)
		if agentUserID == userID.(string) {
			canUpdate = true
		}
	} else if userRole == "user" && booking.UserID == userID.(string) && req.BookingStatus == "cancelled" {
		canUpdate = true
	}

	if !canUpdate {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Update booking
	now := time.Now()
	query := `
		UPDATE bookings SET
			booking_status = $1,
			cancellation_reason = $2,
			cancelled_at = $3,
			cancelled_by = $4,
			updated_at = $5
		WHERE id::text = $6
		RETURNING id, booking_number, booking_status, payment_status, updated_at
	`

	var cancelledAt *time.Time
	if req.BookingStatus == "cancelled" {
		cancelledAt = &now
	}

	err = h.db.QueryRow(
		query,
		req.BookingStatus, req.CancellationReason, cancelledAt, userID, now, bookingID,
	).Scan(&booking.ID, &booking.BookingNumber, &booking.BookingStatus, &booking.PaymentStatus, &booking.UpdatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating booking"})
		return
	}

	c.JSON(http.StatusOK, booking)
}

// CancelBooking cancels a booking
func (h *BookingHandler) CancelBooking(c *gin.Context) {
	userID, _ := c.Get("userID")
	bookingID := c.Param("id")

	reason := c.PostForm("reason")

	// Get booking details
	var booking models.Booking
	err := h.db.QueryRow(`
		SELECT id, user_id, booking_status, payment_status, final_amount
		FROM bookings WHERE id::text = $1
	`, bookingID).Scan(&booking.ID, &booking.UserID, &booking.BookingStatus, &booking.PaymentStatus, &booking.FinalAmount)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	// Check if user owns the booking
	if booking.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Check if booking can be cancelled
	if booking.BookingStatus == "cancelled" || booking.BookingStatus == "completed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Booking cannot be cancelled"})
		return
	}

	// Update booking status
	now := time.Now()
	query := `
		UPDATE bookings SET
			booking_status = 'cancelled',
			cancellation_reason = $1,
			cancelled_at = $2,
			cancelled_by = $3,
			refund_status = 'pending',
			updated_at = $4
		WHERE id::text = $5
	`

	_, err = h.db.Exec(query, reason, now, userID, now, bookingID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error cancelling booking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking cancelled successfully",
		"booking_id": bookingID,
		"refund_status": "pending",
	})
}

// Helper functions
func (h *BookingHandler) getBookingTravelers(bookingID string) ([]models.BookingTraveler, error) {
	query := `
		SELECT id, booking_id, first_name, last_name, date_of_birth,
		       gender, id_type, id_number, nationality, passport_number,
		       passport_expiry, special_requirements, created_at, updated_at
		FROM booking_travelers
		WHERE booking_id::text = $1
	`

	rows, err := h.db.Query(query, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	travelers := []models.BookingTraveler{}
	for rows.Next() {
		var traveler models.BookingTraveler
		err := rows.Scan(
			&traveler.ID, &traveler.BookingID, &traveler.FirstName, &traveler.LastName,
			&traveler.DateOfBirth, &traveler.Gender, &traveler.IDType, &traveler.IDNumber,
			&traveler.Nationality, &traveler.PassportNumber, &traveler.PassportExpiry,
			&traveler.SpecialRequirements, &traveler.CreatedAt, &traveler.UpdatedAt,
		)
		if err != nil {
			continue
		}
		travelers = append(travelers, traveler)
	}

	return travelers, nil
}

func (h *BookingHandler) getBookingPayments(bookingID string) ([]models.Payment, error) {
	query := `
		SELECT id, booking_id, user_id, payment_method, payment_gateway,
		       transaction_id, gateway_transaction_id, amount, currency,
		       status, payment_type, paid_at, created_at, updated_at
		FROM payments
		WHERE booking_id::text = $1
		ORDER BY created_at DESC
	`

	rows, err := h.db.Query(query, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	payments := []models.Payment{}
	for rows.Next() {
		var payment models.Payment
		err := rows.Scan(
			&payment.ID, &payment.BookingID, &payment.UserID, &payment.PaymentMethod,
			&payment.PaymentGateway, &payment.TransactionID, &payment.GatewayTransactionID,
			&payment.Amount, &payment.Currency, &payment.Status, &payment.PaymentType,
			&payment.PaidAt, &payment.CreatedAt, &payment.UpdatedAt,
		)
		if err != nil {
			continue
		}
		payments = append(payments, payment)
	}

	return payments, nil
}

// Made with Bob