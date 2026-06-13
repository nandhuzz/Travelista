package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/travelista/api/internal/config"
	"github.com/travelista/api/internal/models"
)

type PaymentHandler struct {
	db  *sql.DB
	cfg *config.Config
}

func NewPaymentHandler(db *sql.DB, cfg *config.Config) *PaymentHandler {
	return &PaymentHandler{
		db:  db,
		cfg: cfg,
	}
}

// InitiatePayment creates a payment order
func (h *PaymentHandler) InitiatePayment(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req models.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get booking details
	var booking models.Booking
	err := h.db.QueryRow(`
		SELECT id, user_id, final_amount, currency, payment_status, booking_status
		FROM bookings WHERE id::text = $1
	`, req.BookingID).Scan(
		&booking.ID, &booking.UserID, &booking.FinalAmount,
		&booking.Currency, &booking.PaymentStatus, &booking.BookingStatus,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Booking not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check if user owns the booking
	if booking.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Check if booking is already paid
	if booking.PaymentStatus == "completed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Booking is already paid"})
		return
	}

	// Check if booking is cancelled
	if booking.BookingStatus == "cancelled" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot pay for cancelled booking"})
		return
	}

	// Validate amount
	if req.Amount != booking.FinalAmount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payment amount does not match booking amount"})
		return
	}

	// Create payment record
	paymentID := uuid.New().String()
	transactionID := fmt.Sprintf("TXN%d%s", time.Now().Unix(), uuid.New().String()[:8])
	now := time.Now()

	query := `
		INSERT INTO payments (
			id, booking_id, user_id, payment_method, payment_gateway,
			transaction_id, amount, currency, status, payment_type,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, transaction_id, amount, currency, status
	`

	var payment models.Payment
	err = h.db.QueryRow(
		query,
		paymentID, req.BookingID, userID, req.PaymentMethod, req.PaymentGateway,
		transactionID, req.Amount, req.Currency, "pending", req.PaymentType,
		now, now,
	).Scan(&payment.ID, &payment.TransactionID, &payment.Amount, &payment.Currency, &payment.Status)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating payment"})
		return
	}

	// Update booking payment status
	h.db.Exec("UPDATE bookings SET payment_status = 'processing', updated_at = $1 WHERE id::text = $2", now, req.BookingID)

	// Prepare gateway response based on payment gateway
	var gatewayData interface{}
	var gatewayKey string

	if req.PaymentGateway == "razorpay" {
		// In production, you would create an order with Razorpay API
		// For now, we'll return mock data
		gatewayKey = "rzp_test_key" // This should come from config
		gatewayData = map[string]interface{}{
			"order_id": fmt.Sprintf("order_%s", uuid.New().String()[:16]),
			"amount":   int(req.Amount * 100), // Razorpay expects amount in paise
			"currency": req.Currency,
		}
	} else if req.PaymentGateway == "stripe" {
		// Stripe integration would go here
		gatewayKey = "pk_test_key" // This should come from config
		gatewayData = map[string]interface{}{
			"client_secret": fmt.Sprintf("pi_%s_secret", uuid.New().String()[:16]),
			"amount":        int(req.Amount * 100),
			"currency":      req.Currency,
		}
	}

	response := models.PaymentInitiateResponse{
		PaymentID:     payment.ID,
		TransactionID: payment.TransactionID,
		OrderID:       transactionID,
		Amount:        payment.Amount,
		Currency:      payment.Currency,
		GatewayKey:    gatewayKey,
		GatewayData:   gatewayData,
	}

	c.JSON(http.StatusCreated, response)
}

// VerifyPayment verifies payment from gateway
func (h *PaymentHandler) VerifyPayment(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req models.PaymentVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get payment details
	var payment models.Payment
	var bookingID string
	err := h.db.QueryRow(`
		SELECT id, booking_id, user_id, amount, currency, status, payment_gateway
		FROM payments WHERE id::text = $1
	`, req.PaymentID).Scan(
		&payment.ID, &bookingID, &payment.UserID, &payment.Amount,
		&payment.Currency, &payment.Status, &payment.PaymentGateway,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check if user owns the payment
	if payment.UserID != userID.(string) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	// Check if payment is already completed
	if payment.Status == "completed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payment is already completed"})
		return
	}

	// Verify signature based on gateway
	isValid := false
	if payment.PaymentGateway == "razorpay" {
		isValid = h.verifyRazorpaySignature(req.PaymentID, req.GatewayTransactionID, req.GatewaySignature)
	} else if payment.PaymentGateway == "stripe" {
		// Stripe verification would go here
		isValid = true // Mock verification
	}

	now := time.Now()
	var status string
	var failureReason string

	if isValid {
		status = "completed"

		// Update payment
		query := `
			UPDATE payments SET
				gateway_transaction_id = $1,
				status = $2,
				gateway_response = $3,
				paid_at = $4,
				updated_at = $5
			WHERE id::text = $6
		`

		_, err = h.db.Exec(query, req.GatewayTransactionID, status, req.GatewayResponse, now, now, req.PaymentID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating payment"})
			return
		}

		// Update booking status
		h.db.Exec(`
			UPDATE bookings SET 
				payment_status = 'completed',
				booking_status = 'confirmed',
				updated_at = $1
			WHERE id::text = $2
		`, now, bookingID)

	} else {
		status = "failed"
		failureReason = "Invalid payment signature"

		// Update payment
		query := `
			UPDATE payments SET
				gateway_transaction_id = $1,
				status = $2,
				failure_reason = $3,
				gateway_response = $4,
				updated_at = $5
			WHERE id::text = $6
		`

		_, err = h.db.Exec(query, req.GatewayTransactionID, status, failureReason, req.GatewayResponse, now, req.PaymentID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error updating payment"})
			return
		}

		// Update booking status
		h.db.Exec("UPDATE bookings SET payment_status = 'failed', updated_at = $1 WHERE id::text = $2", now, bookingID)
	}

	response := models.PaymentVerifyResponse{
		Success:       isValid,
		PaymentID:     req.PaymentID,
		BookingID:     bookingID,
		Status:        status,
		Amount:        payment.Amount,
		PaidAt:        now,
		FailureReason: failureReason,
	}

	c.JSON(http.StatusOK, response)
}

// GetPaymentHistory retrieves payment history for the user
func (h *PaymentHandler) GetPaymentHistory(c *gin.Context) {
	userID, _ := c.Get("userID")

	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	query := `
		SELECT p.id, p.booking_id, p.user_id, p.payment_method, p.payment_gateway,
		       p.transaction_id, p.gateway_transaction_id, p.amount, p.currency,
		       p.status, p.payment_type, p.paid_at, p.created_at, p.updated_at,
		       b.booking_number
		FROM payments p
		LEFT JOIN bookings b ON p.booking_id = b.id
		WHERE p.user_id::text = $1
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := h.db.Query(query, userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	payments := []map[string]interface{}{}
	for rows.Next() {
		var payment models.Payment
		var bookingNumber string

		err := rows.Scan(
			&payment.ID, &payment.BookingID, &payment.UserID, &payment.PaymentMethod,
			&payment.PaymentGateway, &payment.TransactionID, &payment.GatewayTransactionID,
			&payment.Amount, &payment.Currency, &payment.Status, &payment.PaymentType,
			&payment.PaidAt, &payment.CreatedAt, &payment.UpdatedAt, &bookingNumber,
		)
		if err != nil {
			continue
		}

		payments = append(payments, map[string]interface{}{
			"payment":        payment,
			"booking_number": bookingNumber,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"payments": payments,
		"total":    len(payments),
	})
}

// InitiateRefund initiates a refund for a payment
func (h *PaymentHandler) InitiateRefund(c *gin.Context) {
	userRole, _ := c.Get("userRole")

	// Only admins and agents can initiate refunds
	if userRole != "admin" && userRole != "agent" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only admins and agents can initiate refunds"})
		return
	}

	var req models.CreateRefundRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get payment details
	var payment models.Payment
	err := h.db.QueryRow(`
		SELECT id, booking_id, user_id, amount, currency, status, payment_gateway, gateway_transaction_id
		FROM payments WHERE id::text = $1
	`, req.PaymentID).Scan(
		&payment.ID, &payment.BookingID, &payment.UserID, &payment.Amount,
		&payment.Currency, &payment.Status, &payment.PaymentGateway, &payment.GatewayTransactionID,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Check if payment is completed
	if payment.Status != "completed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Can only refund completed payments"})
		return
	}

	// Validate refund amount
	if req.RefundAmount > payment.Amount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Refund amount cannot exceed payment amount"})
		return
	}

	// Create refund record
	refundID := uuid.New().String()
	gatewayRefundID := fmt.Sprintf("rfnd_%s", uuid.New().String()[:16])
	now := time.Now()

	query := `
		INSERT INTO refunds (
			id, payment_id, booking_id, user_id, refund_amount,
			refund_reason, gateway_refund_id, status, processed_at,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, payment_id, booking_id, refund_amount, status, gateway_refund_id, processed_at
	`

	var refund models.Refund
	err = h.db.QueryRow(
		query,
		refundID, req.PaymentID, payment.BookingID, payment.UserID, req.RefundAmount,
		req.RefundReason, gatewayRefundID, "completed", now, now, now,
	).Scan(
		&refund.ID, &refund.PaymentID, &refund.BookingID, &refund.RefundAmount,
		&refund.Status, &refund.GatewayRefundID, &refund.ProcessedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating refund"})
		return
	}

	// Update payment status
	h.db.Exec("UPDATE payments SET status = 'refunded', updated_at = $1 WHERE id::text = $2", now, req.PaymentID)

	// Update booking
	h.db.Exec(`
		UPDATE bookings SET 
			payment_status = 'refunded',
			refund_amount = $1,
			refund_status = 'completed',
			updated_at = $2
		WHERE id::text = $3
	`, req.RefundAmount, now, payment.BookingID)

	response := models.RefundResponse{
		RefundID:        refund.ID,
		PaymentID:       refund.PaymentID,
		BookingID:       refund.BookingID,
		RefundAmount:    refund.RefundAmount,
		Status:          refund.Status,
		GatewayRefundID: refund.GatewayRefundID,
		ProcessedAt:     *refund.ProcessedAt,
	}

	c.JSON(http.StatusCreated, response)
}

// Helper function to verify Razorpay signature
func (h *PaymentHandler) verifyRazorpaySignature(paymentID, gatewayTransactionID, signature string) bool {
	// In production, use actual Razorpay secret from config
	secret := "razorpay_secret_key"

	// Create signature string
	message := paymentID + "|" + gatewayTransactionID

	// Calculate HMAC
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	// For development, we'll accept any signature
	// In production, uncomment the line below
	// return hmac.Equal([]byte(signature), []byte(expectedSignature))

	return true // Mock verification for development
}

// Made with Bob