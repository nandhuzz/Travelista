# Travelista - API Documentation

## Overview

RESTful API documentation for the Travelista platform. All endpoints follow REST conventions and return JSON responses.

**Base URL**: `https://api.travelista.com/api/v1`  
**WebSocket URL**: `wss://api.travelista.com/ws`

## API Conventions

### Request Format
- **Content-Type**: `application/json`
- **Authorization**: `Bearer {token}` (for authenticated endpoints)
- **API Version**: Included in URL path (`/api/v1/`)

### Response Format
```json
{
  "success": true,
  "data": {},
  "message": "Success message",
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 100,
    "totalPages": 5
  }
}
```

### Error Response Format
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human readable error message",
    "details": {}
  }
}
```

### HTTP Status Codes
- `200 OK` - Successful GET, PUT, PATCH
- `201 Created` - Successful POST
- `204 No Content` - Successful DELETE
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Missing or invalid authentication
- `403 Forbidden` - Insufficient permissions
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource conflict
- `422 Unprocessable Entity` - Validation error
- `429 Too Many Requests` - Rate limit exceeded
- `500 Internal Server Error` - Server error

### Pagination
Query parameters for paginated endpoints:
- `page` - Page number (default: 1)
- `limit` - Items per page (default: 20, max: 100)
- `sort` - Sort field (e.g., `created_at`)
- `order` - Sort order (`asc` or `desc`)

### Filtering
Use query parameters for filtering:
- `filter[field]=value`
- `search=query` - Full-text search

## Authentication Endpoints

### Register User
```http
POST /auth/register
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "firstName": "John",
  "lastName": "Doe",
  "phone": "+919876543210",
  "role": "user"
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "data": {
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "firstName": "John",
      "lastName": "Doe",
      "role": "user"
    },
    "tokens": {
      "accessToken": "jwt_token",
      "refreshToken": "refresh_token",
      "expiresIn": 86400
    }
  }
}
```

### Login
```http
POST /auth/login
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "user": {
      "id": "uuid",
      "email": "user@example.com",
      "firstName": "John",
      "lastName": "Doe",
      "role": "user"
    },
    "tokens": {
      "accessToken": "jwt_token",
      "refreshToken": "refresh_token",
      "expiresIn": 86400
    }
  }
}
```

### OAuth Login (Google)
```http
POST /auth/oauth/google
```

**Request Body:**
```json
{
  "token": "google_oauth_token"
}
```

**Response:** `200 OK` (Same as login)

### Refresh Token
```http
POST /auth/refresh
```

**Request Body:**
```json
{
  "refreshToken": "refresh_token"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "accessToken": "new_jwt_token",
    "refreshToken": "new_refresh_token",
    "expiresIn": 86400
  }
}
```

### Logout
```http
POST /auth/logout
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Forgot Password
```http
POST /auth/forgot-password
```

**Request Body:**
```json
{
  "email": "user@example.com"
}
```

**Response:** `200 OK`

### Reset Password
```http
POST /auth/reset-password
```

**Request Body:**
```json
{
  "token": "reset_token",
  "password": "NewSecurePass123!"
}
```

**Response:** `200 OK`

### Verify Email
```http
POST /auth/verify-email
```

**Request Body:**
```json
{
  "token": "verification_token"
}
```

**Response:** `200 OK`

### Enable 2FA
```http
POST /auth/2fa/enable
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "secret": "2fa_secret",
    "qrCode": "data:image/png;base64,..."
  }
}
```

### Verify 2FA
```http
POST /auth/2fa/verify
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "code": "123456"
}
```

**Response:** `200 OK`

## User Endpoints

### Get Current User
```http
GET /users/me
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "email": "user@example.com",
    "firstName": "John",
    "lastName": "Doe",
    "phone": "+919876543210",
    "avatar": "https://cdn.travelista.com/avatars/uuid.jpg",
    "role": "user",
    "emailVerified": true,
    "phoneVerified": false,
    "twoFactorEnabled": false,
    "createdAt": "2026-01-01T00:00:00Z"
  }
}
```

### Update Current User
```http
PUT /users/me
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "firstName": "John",
  "lastName": "Doe",
  "phone": "+919876543210",
  "bio": "Travel enthusiast",
  "dateOfBirth": "1990-01-01",
  "gender": "male"
}
```

**Response:** `200 OK`

### Upload Avatar
```http
POST /users/me/avatar
Authorization: Bearer {token}
Content-Type: multipart/form-data
```

**Request Body:**
```
file: [image file]
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "avatarUrl": "https://cdn.travelista.com/avatars/uuid.jpg"
  }
}
```

### Get User by ID
```http
GET /users/:id
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Get User Devices
```http
GET /users/me/devices
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "deviceName": "Chrome on Windows",
      "ipAddress": "192.168.1.1",
      "lastActivity": "2026-06-13T10:00:00Z",
      "isCurrent": true
    }
  ]
}
```

### Revoke Device
```http
DELETE /users/me/devices/:deviceId
Authorization: Bearer {token}
```

**Response:** `204 No Content`

## Destination Endpoints

### List Destinations
```http
GET /destinations?page=1&limit=20&search=bali&sort=popularity
```

**Query Parameters:**
- `page` - Page number
- `limit` - Items per page
- `search` - Search query
- `country` - Filter by country
- `featured` - Filter featured destinations (true/false)
- `sort` - Sort by (name, popularity, rating)
- `order` - Sort order (asc, desc)

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "name": "Bali",
      "slug": "bali",
      "description": "Beautiful island paradise",
      "country": "Indonesia",
      "city": "Denpasar",
      "coverImage": "https://cdn.travelista.com/destinations/bali.jpg",
      "rating": 4.8,
      "reviewCount": 1250,
      "popularityScore": 9500,
      "isFeatured": true
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 150,
    "totalPages": 8
  }
}
```

### Get Destination Details
```http
GET /destinations/:id
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "name": "Bali",
    "slug": "bali",
    "description": "Detailed description...",
    "country": "Indonesia",
    "state": "Bali",
    "city": "Denpasar",
    "latitude": -8.3405,
    "longitude": 115.0920,
    "timezone": "Asia/Makassar",
    "currency": "IDR",
    "language": "Indonesian",
    "bestTimeToVisit": "April to October",
    "averageTemperature": {
      "min": 24,
      "max": 32
    },
    "popularActivities": ["Surfing", "Temple visits", "Yoga"],
    "nearbyAttractions": ["Ubud", "Seminyak", "Uluwatu"],
    "gallery": [
      {
        "id": "uuid",
        "type": "image",
        "url": "https://cdn.travelista.com/destinations/bali-1.jpg",
        "thumbnail": "https://cdn.travelista.com/destinations/bali-1-thumb.jpg"
      }
    ],
    "rating": 4.8,
    "reviewCount": 1250,
    "packageCount": 45
  }
}
```

### Create Destination (Admin/Agent)
```http
POST /destinations
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "name": "Bali",
  "description": "Beautiful island paradise",
  "country": "Indonesia",
  "state": "Bali",
  "city": "Denpasar",
  "latitude": -8.3405,
  "longitude": 115.0920,
  "bestTimeToVisit": "April to October"
}
```

**Response:** `201 Created`

### Update Destination
```http
PUT /destinations/:id
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Search Destinations
```http
GET /destinations/search?q=beach&country=Indonesia
```

**Response:** `200 OK`

### Get Trending Destinations
```http
GET /destinations/trending?limit=10
```

**Response:** `200 OK`

## Package Endpoints

### List Packages
```http
GET /packages?destination=uuid&minPrice=1000&maxPrice=50000
```

**Query Parameters:**
- `destination` - Filter by destination ID
- `agent` - Filter by agent ID
- `minPrice` - Minimum price
- `maxPrice` - Maximum price
- `duration` - Filter by duration (days)
- `packageType` - Filter by type
- `difficulty` - Filter by difficulty level
- `featured` - Filter featured packages
- `sort` - Sort by (price, rating, popularity)

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "title": "5 Days Bali Adventure",
      "slug": "5-days-bali-adventure",
      "description": "Experience the best of Bali",
      "destination": {
        "id": "uuid",
        "name": "Bali",
        "country": "Indonesia"
      },
      "agent": {
        "id": "uuid",
        "companyName": "Travel Co",
        "rating": 4.7
      },
      "durationDays": 5,
      "durationNights": 4,
      "basePrice": 25000,
      "finalPrice": 22500,
      "discountPercentage": 10,
      "coverImage": "https://cdn.travelista.com/packages/uuid.jpg",
      "rating": 4.9,
      "reviewCount": 89,
      "bookingCount": 234,
      "availabilityStatus": "available",
      "isFeatured": true
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 45,
    "totalPages": 3
  }
}
```

### Get Package Details
```http
GET /packages/:id
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "title": "5 Days Bali Adventure",
    "slug": "5-days-bali-adventure",
    "description": "Detailed description...",
    "destination": {
      "id": "uuid",
      "name": "Bali",
      "country": "Indonesia"
    },
    "agent": {
      "id": "uuid",
      "companyName": "Travel Co",
      "rating": 4.7,
      "totalBookings": 1250
    },
    "durationDays": 5,
    "durationNights": 4,
    "maxGroupSize": 15,
    "minGroupSize": 2,
    "difficultyLevel": "moderate",
    "packageType": "adventure",
    "inclusions": [
      "Accommodation",
      "Breakfast",
      "Airport transfers",
      "Guided tours"
    ],
    "exclusions": [
      "Flights",
      "Travel insurance",
      "Personal expenses"
    ],
    "basePrice": 25000,
    "finalPrice": 22500,
    "discountPercentage": 10,
    "currency": "INR",
    "itinerary": [
      {
        "dayNumber": 1,
        "title": "Arrival in Bali",
        "description": "Airport pickup and hotel check-in",
        "activities": ["Airport transfer", "Hotel check-in", "Welcome dinner"],
        "mealsIncluded": ["Dinner"],
        "accommodationType": "4-star hotel"
      }
    ],
    "gallery": [
      {
        "id": "uuid",
        "type": "image",
        "url": "https://cdn.travelista.com/packages/uuid-1.jpg"
      }
    ],
    "rating": 4.9,
    "reviewCount": 89,
    "bookingCount": 234,
    "availabilityStatus": "available",
    "startDate": "2026-07-01",
    "endDate": "2026-12-31",
    "termsAndConditions": "Terms...",
    "cancellationPolicy": "Cancellation policy..."
  }
}
```

### Create Package (Agent)
```http
POST /packages
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "destinationId": "uuid",
  "title": "5 Days Bali Adventure",
  "description": "Experience the best of Bali",
  "durationDays": 5,
  "durationNights": 4,
  "maxGroupSize": 15,
  "minGroupSize": 2,
  "difficultyLevel": "moderate",
  "packageType": "adventure",
  "inclusions": ["Accommodation", "Breakfast"],
  "exclusions": ["Flights"],
  "basePrice": 25000,
  "discountPercentage": 10,
  "startDate": "2026-07-01",
  "endDate": "2026-12-31"
}
```

**Response:** `201 Created`

### Update Package
```http
PUT /packages/:id
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Delete Package
```http
DELETE /packages/:id
Authorization: Bearer {token}
```

**Response:** `204 No Content`

### Add Package Itinerary
```http
POST /packages/:id/itinerary
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "dayNumber": 1,
  "title": "Arrival in Bali",
  "description": "Airport pickup and hotel check-in",
  "activities": ["Airport transfer", "Hotel check-in"],
  "mealsIncluded": ["Dinner"],
  "accommodationType": "4-star hotel"
}
```

**Response:** `201 Created`

### Upload Package Media
```http
POST /packages/:id/media
Authorization: Bearer {token}
Content-Type: multipart/form-data
```

**Request Body:**
```
file: [image/video file]
title: "Media title"
description: "Media description"
```

**Response:** `201 Created`

## Booking Endpoints

### Create Booking
```http
POST /bookings
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "packageId": "uuid",
  "travelStartDate": "2026-08-01",
  "numberOfTravelers": 2,
  "travelers": [
    {
      "firstName": "John",
      "lastName": "Doe",
      "dateOfBirth": "1990-01-01",
      "gender": "male",
      "idType": "passport",
      "idNumber": "AB1234567",
      "nationality": "Indian"
    }
  ],
  "specialRequests": "Vegetarian meals",
  "couponCode": "SUMMER2026"
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "bookingNumber": "TRV-2026-001234",
    "packageId": "uuid",
    "travelStartDate": "2026-08-01",
    "travelEndDate": "2026-08-05",
    "numberOfTravelers": 2,
    "totalAmount": 50000,
    "discountAmount": 5000,
    "taxAmount": 2250,
    "finalAmount": 47250,
    "paymentStatus": "pending",
    "bookingStatus": "pending"
  }
}
```

### Get User Bookings
```http
GET /bookings?status=confirmed&page=1
Authorization: Bearer {token}
```

**Query Parameters:**
- `status` - Filter by booking status
- `paymentStatus` - Filter by payment status
- `page` - Page number
- `limit` - Items per page

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "bookingNumber": "TRV-2026-001234",
      "package": {
        "id": "uuid",
        "title": "5 Days Bali Adventure",
        "coverImage": "https://cdn.travelista.com/packages/uuid.jpg"
      },
      "travelStartDate": "2026-08-01",
      "travelEndDate": "2026-08-05",
      "numberOfTravelers": 2,
      "finalAmount": 47250,
      "paymentStatus": "completed",
      "bookingStatus": "confirmed",
      "createdAt": "2026-06-13T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 5,
    "totalPages": 1
  }
}
```

### Get Booking Details
```http
GET /bookings/:id
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "bookingNumber": "TRV-2026-001234",
    "package": {
      "id": "uuid",
      "title": "5 Days Bali Adventure",
      "destination": {
        "name": "Bali",
        "country": "Indonesia"
      }
    },
    "agent": {
      "id": "uuid",
      "companyName": "Travel Co",
      "phone": "+919876543210"
    },
    "travelStartDate": "2026-08-01",
    "travelEndDate": "2026-08-05",
    "numberOfTravelers": 2,
    "travelers": [
      {
        "firstName": "John",
        "lastName": "Doe",
        "dateOfBirth": "1990-01-01"
      }
    ],
    "totalAmount": 50000,
    "discountAmount": 5000,
    "taxAmount": 2250,
    "finalAmount": 47250,
    "paymentStatus": "completed",
    "bookingStatus": "confirmed",
    "specialRequests": "Vegetarian meals",
    "createdAt": "2026-06-13T10:00:00Z"
  }
}
```

### Cancel Booking
```http
PUT /bookings/:id/cancel
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "reason": "Change of plans"
}
```

**Response:** `200 OK`

### Download Invoice
```http
GET /bookings/:id/invoice
Authorization: Bearer {token}
```

**Response:** `200 OK` (PDF file)

## Payment Endpoints

### Create Payment
```http
POST /payments/create
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "bookingId": "uuid",
  "paymentMethod": "credit_card",
  "paymentGateway": "razorpay",
  "amount": 47250
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "data": {
    "paymentId": "uuid",
    "orderId": "order_xyz123",
    "amount": 47250,
    "currency": "INR",
    "gatewayData": {
      "key": "rzp_test_key",
      "orderId": "order_xyz123"
    }
  }
}
```

### Verify Payment
```http
POST /payments/verify
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "paymentId": "uuid",
  "gatewayTransactionId": "pay_xyz123",
  "signature": "signature_hash"
}
```

**Response:** `200 OK`

### Get Payment History
```http
GET /payments/history?page=1
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Request Refund
```http
POST /payments/refund
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "paymentId": "uuid",
  "bookingId": "uuid",
  "reason": "Cancellation"
}
```

**Response:** `201 Created`

## Wallet Endpoints

### Get Wallet Balance
```http
GET /wallet/balance
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "balance": 5000,
    "currency": "INR",
    "status": "active"
  }
}
```

### Get Wallet Transactions
```http
GET /wallet/transactions?page=1
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "type": "credit",
      "amount": 1000,
      "balanceBefore": 4000,
      "balanceAfter": 5000,
      "description": "Refund for booking TRV-2026-001234",
      "createdAt": "2026-06-13T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 15,
    "totalPages": 1
  }
}
```

### Add Money to Wallet
```http
POST /wallet/add
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "amount": 5000,
  "paymentMethod": "upi"
}
```

**Response:** `201 Created`

## Review Endpoints

### Create Review
```http
POST /reviews
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "bookingId": "uuid",
  "packageId": "uuid",
  "overallRating": 5,
  "packageRating": 5,
  "agentRating": 4.5,
  "driverRating": 5,
  "vehicleRating": 4,
  "title": "Amazing experience!",
  "comment": "Had a wonderful time in Bali...",
  "pros": "Great itinerary, friendly guide",
  "cons": "Hotel could be better"
}
```

**Response:** `201 Created`

### Get Package Reviews
```http
GET /reviews/package/:packageId?page=1&sort=recent
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "user": {
        "id": "uuid",
        "firstName": "John",
        "lastName": "Doe",
        "avatar": "https://cdn.travelista.com/avatars/uuid.jpg"
      },
      "overallRating": 5,
      "title": "Amazing experience!",
      "comment": "Had a wonderful time...",
      "isVerified": true,
      "helpfulCount": 15,
      "agentResponse": "Thank you for your feedback!",
      "createdAt": "2026-06-10T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 89,
    "totalPages": 5,
    "averageRating": 4.9
  }
}
```

### Update Review
```http
PUT /reviews/:id
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Delete Review
```http
DELETE /reviews/:id
Authorization: Bearer {token}
```

**Response:** `204 No Content`

### Mark Review as Helpful
```http
POST /reviews/:id/helpful
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "isHelpful": true
}
```

**Response:** `200 OK`

### Agent Response to Review
```http
POST /reviews/:id/response
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "response": "Thank you for your feedback!"
}
```

**Response:** `200 OK`

## Experience/Social Endpoints

### Create Experience
```http
POST /experiences
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "title": "My Bali Adventure",
  "content": "Sharing my amazing trip to Bali...",
  "experienceType": "story",
  "destinationId": "uuid",
  "bookingId": "uuid",
  "tags": ["bali", "adventure", "beach"],
  "location": "Bali, Indonesia",
  "travelDate": "2026-08-01",
  "visibility": "public"
}
```

**Response:** `201 Created`

### Get Experience Feed
```http
GET /experiences?page=1&type=story&sort=recent
Authorization: Bearer {token}
```

**Query Parameters:**
- `type` - Filter by experience type
- `destination` - Filter by destination
- `user` - Filter by user
- `following` - Show only from followed users (true/false)
- `sort` - Sort by (recent, popular, trending)

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "user": {
        "id": "uuid",
        "firstName": "John",
        "lastName": "Doe",
        "avatar": "https://cdn.travelista.com/avatars/uuid.jpg"
      },
      "title": "My Bali Adventure",
      "content": "Sharing my amazing trip...",
      "experienceType": "story",
      "destination": {
        "id": "uuid",
        "name": "Bali"
      },
      "media": [
        {
          "id": "uuid",
          "type": "image",
          "url": "https://cdn.travelista.com/experiences/uuid-1.jpg",
          "thumbnail": "https://cdn.travelista.com/experiences/uuid-1-thumb.jpg"
        }
      ],
      "likeCount": 125,
      "commentCount": 23,
      "isLiked": false,
      "createdAt": "2026-06-13T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 500,
    "totalPages": 25
  }
}
```

### Get Experience Details
```http
GET /experiences/:id
```

**Response:** `200 OK`

### Update Experience
```http
PUT /experiences/:id
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Delete Experience
```http
DELETE /experiences/:id
Authorization: Bearer {token}
```

**Response:** `204 No Content`

### Like Experience
```http
POST /experiences/:id/like
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Unlike Experience
```http
DELETE /experiences/:id/like
Authorization: Bearer {token}
```

**Response:** `204 No Content`

### Comment on Experience
```http
POST /experiences/:id/comment
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "content": "Great photos!",
  "parentCommentId": "uuid"
}
```

**Response:** `201 Created`

### Get Experience Comments
```http
GET /experiences/:id/comments?page=1
```

**Response:** `200 OK`

### Upload Experience Media
```http
POST /experiences/:id/media
Authorization: Bearer {token}
Content-Type: multipart/form-data
```

**Request Body:**
```
file: [image/video file]
caption: "Beautiful sunset"
```

**Response:** `201 Created`

## Wishlist Endpoints

### Add to Wishlist
```http
POST /wishlist
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "packageId": "uuid",
  "notes": "For summer vacation"
}
```

**Response:** `201 Created`

### Get Wishlist
```http
GET /wishlist?page=1
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "package": {
        "id": "uuid",
        "title": "5 Days Bali Adventure",
        "coverImage": "https://cdn.travelista.com/packages/uuid.jpg",
        "finalPrice": 22500,
        "rating": 4.9
      },
      "notes": "For summer vacation",
      "createdAt": "2026-06-13T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 8,
    "totalPages": 1
  }
}
```

### Remove from Wishlist
```http
DELETE /wishlist/:id
Authorization: Bearer {token}
```

**Response:** `204 No Content`

## Follow/Social Endpoints

### Follow User
```http
POST /users/:id/follow
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Unfollow User
```http
DELETE /users/:id/follow
Authorization: Bearer {token}
```

**Response:** `204 No Content`

### Get Followers
```http
GET /users/:id/followers?page=1
```

**Response:** `200 OK`

### Get Following
```http
GET /users/:id/following?page=1
```

**Response:** `200 OK`

## Vehicle Endpoints (Admin/Agent)

### List Vehicles
```http
GET /vehicles?type=suv&status=available
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Get Vehicle Details
```http
GET /vehicles/:id
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Create Vehicle
```http
POST /vehicles
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "vehicleNumber": "VEH-001",
  "vehicleType": "suv",
  "make": "Toyota",
  "model": "Fortuner",
  "year": 2023,
  "seatCapacity": 7,
  "registrationNumber": "DL01AB1234",
  "fuelType": "diesel",
  "transmissionType": "automatic"
}
```

**Response:** `201 Created`

### Update Vehicle
```http
PUT /vehicles/:id
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Delete Vehicle
```http
DELETE /vehicles/:id
Authorization: Bearer {token}
```

**Response:** `204 No Content`

### Get Vehicle Availability
```http
GET /vehicles/:id/availability?startDate=2026-08-01&endDate=2026-08-05
Authorization: Bearer {token}
```

**Response:** `200 OK`

## Driver Endpoints

### Get Driver Profile
```http
GET /drivers/me
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Update Driver Profile
```http
PUT /drivers/me
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Get Assigned Trips
```http
GET /drivers/me/trips?status=scheduled
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Update Trip Status
```http
PUT /trips/:id/status
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "status": "in_progress",
  "notes": "Started journey"
}
```

**Response:** `200 OK`

### Start Trip
```http
POST /trips/:id/start
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "startMileage": 12345,
  "latitude": -8.3405,
  "longitude": 115.0920
}
```

**Response:** `200 OK`

### End Trip
```http
POST /trips/:id/end
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "endMileage": 12545,
  "latitude": -8.7092,
  "longitude": 115.1728
}
```

**Response:** `200 OK`

### Update Location (Real-time Tracking)
```http
POST /trips/:id/location
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "latitude": -8.3405,
  "longitude": 115.0920,
  "speed": 45.5,
  "heading": 180
}
```

**Response:** `200 OK`

### Get Driver Earnings
```http
GET /drivers/me/earnings?month=2026-06
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Log Expense
```http
POST /drivers/me/expenses
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "tripId": "uuid",
  "expenseType": "fuel",
  "amount": 2000,
  "description": "Fuel refill",
  "expenseDate": "2026-06-13"
}
```

**Response:** `201 Created`

### Update Availability
```http
PUT /drivers/me/availability
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "status": "available"
}
```

**Response:** `200 OK`

## Chat/Messaging Endpoints

### Get Chat Rooms
```http
GET /chat/rooms?page=1
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Get Chat Messages
```http
GET /chat/rooms/:roomId/messages?page=1
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Send Message
```http
POST /chat/rooms/:roomId/messages
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "messageType": "text",
  "content": "Hello, I have a question about the package"
}
```

**Response:** `201 Created`

### Mark Messages as Read
```http
PUT /chat/rooms/:roomId/read
Authorization: Bearer {token}
```

**Response:** `200 OK`

## Notification Endpoints

### Get Notifications
```http
GET /notifications?page=1&unread=true
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "type": "booking",
      "title": "Booking Confirmed",
      "message": "Your booking TRV-2026-001234 has been confirmed",
      "data": {
        "bookingId": "uuid"
      },
      "actionUrl": "/bookings/uuid",
      "isRead": false,
      "priority": "high",
      "createdAt": "2026-06-13T10:00:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 45,
    "totalPages": 3,
    "unreadCount": 12
  }
}
```

### Mark Notification as Read
```http
PUT /notifications/:id/read
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Mark All as Read
```http
PUT /notifications/read-all
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Update Notification Preferences
```http
PUT /notifications/preferences
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "email": {
    "booking": true,
    "payment": true,
    "promotion": false
  },
  "push": {
    "booking": true,
    "social": true
  },
  "sms": {
    "booking": true,
    "trip": true
  }
}
```

**Response:** `200 OK`

## Search Endpoints

### Global Search
```http
GET /search?q=bali&type=all&page=1
```

**Query Parameters:**
- `q` - Search query
- `type` - Search type (all, destinations, packages, experiences, users)
- `page` - Page number

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "destinations": [],
    "packages": [],
    "experiences": [],
    "users": []
  },
  "meta": {
    "query": "bali",
    "totalResults": 156
  }
}
```

### Search Suggestions
```http
GET /search/suggestions?q=bal
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    "Bali",
    "Bali Adventure Tours",
    "Bali Beach Resorts"
  ]
}
```

### Search History
```http
GET /search/history
Authorization: Bearer {token}
```

**Response:** `200 OK`

## Analytics Endpoints (Admin)

### Dashboard Analytics
```http
GET /analytics/dashboard
Authorization: Bearer {token}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "totalUsers": 10500,
    "totalBookings": 2340,
    "totalRevenue": 58500000,
    "activeAgents": 45,
    "activeDrivers": 78,
    "recentBookings": [],
    "topDestinations": [],
    "revenueChart": []
  }
}
```

### Booking Analytics
```http
GET /analytics/bookings?startDate=2026-01-01&endDate=2026-06-30
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Revenue Analytics
```http
GET /analytics/revenue?period=monthly&year=2026
Authorization: Bearer {token}
```

**Response:** `200 OK`

### User Growth Analytics
```http
GET /analytics/users?period=monthly&year=2026
Authorization: Bearer {token}
```

**Response:** `200 OK`

## Admin Endpoints

### Manage Users
```http
GET /admin/users?role=user&status=active&page=1
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Update User Role
```http
PUT /admin/users/:id/role
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "role": "travel_agent"
}
```

**Response:** `200 OK`

### Suspend User
```http
PUT /admin/users/:id/suspend
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "reason": "Violation of terms"
}
```

**Response:** `200 OK`

### Approve Travel Agent
```http
PUT /admin/agents/:id/approve
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Reject Travel Agent
```http
PUT /admin/agents/:id/reject
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "reason": "Incomplete documentation"
}
```

**Response:** `200 OK`

### Manage Coupons
```http
GET /admin/coupons?page=1
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Create Coupon
```http
POST /admin/coupons
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "code": "SUMMER2026",
  "name": "Summer Sale",
  "discountType": "percentage",
  "discountValue": 15,
  "maxDiscountAmount": 5000,
  "minBookingAmount": 10000,
  "usageLimit": 1000,
  "validFrom": "2026-06-01T00:00:00Z",
  "validUntil": "2026-08-31T23:59:59Z"
}
```

**Response:** `201 Created`

### Support Tickets
```http
GET /admin/support/tickets?status=open&page=1
Authorization: Bearer {token}
```

**Response:** `200 OK`

### Assign Ticket
```http
PUT /admin/support/tickets/:id/assign
Authorization: Bearer {token}
```

**Request Body:**
```json
{
  "assignedTo": "uuid"
}
```

**Response:** `200 OK`

## WebSocket Events

### Connection
```javascript
const socket = io('wss://api.travelista.com/ws', {
  auth: {
    token: 'jwt_token'
  }
});
```

### Events

#### Chat Messages
```javascript
// Send message
socket.emit('chat:message', {
  roomId: 'uuid',
  content: 'Hello'
});

// Receive message
socket.on('chat:message', (data) => {
  console.log(data);
});
```

#### Real-time Tracking
```javascript
// Subscribe to trip tracking
socket.emit('tracking:subscribe', {
  tripId: 'uuid'
});

// Receive location updates
socket.on('tracking:update', (data) => {
  console.log(data.latitude, data.longitude);
});
```

#### Notifications
```javascript
// Receive notifications
socket.on('notification:new', (data) => {
  console.log(data);
});
```

#### Booking Updates
```javascript
// Receive booking status updates
socket.on('booking:status', (data) => {
  console.log(data.bookingId, data.status);
});
```

## Rate Limiting

- **Anonymous**: 100 requests per 15 minutes
- **Authenticated**: 1000 requests per 15 minutes
- **Premium**: 5000 requests per 15 minutes

Rate limit headers:
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1623456789
```

## Webhooks

### Payment Webhook
```http
POST /webhooks/payment/razorpay
```

### Booking Webhook
```http
POST /webhooks/booking/status
```

## Error Codes

| Code | Description |
|------|-------------|
| `AUTH_001` | Invalid credentials |
| `AUTH_002` | Token expired |
| `AUTH_003` | Insufficient permissions |
| `USER_001` | User not found |
| `USER_002` | Email already exists |
| `BOOKING_001` | Package not available |
| `BOOKING_002` | Invalid travel dates |
| `PAYMENT_001` | Payment failed |
| `PAYMENT_002` | Insufficient balance |
| `VALIDATION_001` | Invalid input data |

---

**API Version**: v1  
**Last Updated**: 2026-06-13  
**Maintained By**: API Team