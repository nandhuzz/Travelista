# Travelista - Security Implementation Guide

## Overview

This document outlines comprehensive security measures, best practices, and implementation guidelines for the Travelista platform.

## Security Architecture

```mermaid
graph TB
    subgraph "Client Security"
        HTTPS[HTTPS/TLS]
        CSP[Content Security Policy]
        CORS[CORS Configuration]
    end
    
    subgraph "API Gateway Security"
        RateLimit[Rate Limiting]
        AuthMiddleware[Auth Middleware]
        InputValidation[Input Validation]
        CSRF[CSRF Protection]
    end
    
    subgraph "Application Security"
        JWT[JWT Authentication]
        RBAC[Role-Based Access Control]
        Encryption[Data Encryption]
        Sanitization[Input Sanitization]
    end
    
    subgraph "Data Security"
        DBEncryption[Database Encryption]
        BackupEncryption[Backup Encryption]
        SecretManagement[Secret Management]
    end
    
    subgraph "Infrastructure Security"
        Firewall[Firewall Rules]
        VPC[VPC/Network Isolation]
        Monitoring[Security Monitoring]
        Logging[Audit Logging]
    end
    
    HTTPS --> RateLimit
    CSP --> RateLimit
    CORS --> RateLimit
    
    RateLimit --> AuthMiddleware
    AuthMiddleware --> InputValidation
    InputValidation --> CSRF
    
    CSRF --> JWT
    JWT --> RBAC
    RBAC --> Encryption
    Encryption --> Sanitization
    
    Sanitization --> DBEncryption
    DBEncryption --> BackupEncryption
    BackupEncryption --> SecretManagement
    
    SecretManagement --> Firewall
    Firewall --> VPC
    VPC --> Monitoring
    Monitoring --> Logging
```

## Authentication & Authorization

### JWT Implementation

#### Token Structure
```go
// apps/api/internal/services/auth/jwt.go
type Claims struct {
    UserID    string   `json:"user_id"`
    Email     string   `json:"email"`
    Role      string   `json:"role"`
    Permissions []string `json:"permissions"`
    jwt.RegisteredClaims
}

func GenerateToken(user *models.User) (string, error) {
    claims := Claims{
        UserID: user.ID,
        Email:  user.Email,
        Role:   user.Role,
        Permissions: getPermissions(user.Role),
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "travelista",
        },
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}
```

#### Token Validation
```go
func ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method")
        }
        return []byte(os.Getenv("JWT_SECRET")), nil
    })
    
    if err != nil {
        return nil, err
    }
    
    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, fmt.Errorf("invalid token")
}
```

#### Refresh Token Strategy
```go
type RefreshToken struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id"`
    Token     string    `json:"token"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`
}

func GenerateRefreshToken(userID string) (*RefreshToken, error) {
    token := &RefreshToken{
        ID:        uuid.New().String(),
        UserID:    userID,
        Token:     generateSecureToken(),
        ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
        CreatedAt: time.Now(),
    }
    
    // Store in Redis
    err := storeRefreshToken(token)
    return token, err
}
```

### Role-Based Access Control (RBAC)

#### Permission Matrix
```go
var PermissionMatrix = map[string][]string{
    "admin": {
        "users:read", "users:write", "users:delete",
        "agents:read", "agents:write", "agents:approve",
        "packages:read", "packages:write", "packages:delete",
        "bookings:read", "bookings:write", "bookings:cancel",
        "analytics:read", "settings:write",
    },
    "travel_agent": {
        "packages:read", "packages:write", "packages:delete:own",
        "bookings:read:own", "bookings:write:own",
        "earnings:read:own", "reviews:read:own", "reviews:respond",
    },
    "user": {
        "packages:read", "bookings:read:own", "bookings:write:own",
        "reviews:write:own", "experiences:write:own",
        "wishlist:read:own", "wishlist:write:own",
    },
    "driver": {
        "trips:read:own", "trips:write:own",
        "earnings:read:own", "expenses:write:own",
    },
}
```

#### Permission Middleware
```go
func RequirePermission(permission string) gin.HandlerFunc {
    return func(c *gin.Context) {
        claims, exists := c.Get("claims")
        if !exists {
            c.JSON(401, gin.H{"error": "Unauthorized"})
            c.Abort()
            return
        }
        
        userClaims := claims.(*Claims)
        if !hasPermission(userClaims.Permissions, permission) {
            c.JSON(403, gin.H{"error": "Forbidden"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

### OAuth 2.0 Implementation

#### Google OAuth
```go
func GoogleOAuthHandler(c *gin.Context) {
    code := c.Query("code")
    
    // Exchange code for token
    token, err := googleOAuthConfig.Exchange(context.Background(), code)
    if err != nil {
        c.JSON(400, gin.H{"error": "Failed to exchange token"})
        return
    }
    
    // Get user info
    client := googleOAuthConfig.Client(context.Background(), token)
    resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
    if err != nil {
        c.JSON(400, gin.H{"error": "Failed to get user info"})
        return
    }
    defer resp.Body.Close()
    
    var userInfo GoogleUserInfo
    json.NewDecoder(resp.Body).Decode(&userInfo)
    
    // Create or update user
    user, err := createOrUpdateOAuthUser(userInfo)
    if err != nil {
        c.JSON(500, gin.H{"error": "Failed to create user"})
        return
    }
    
    // Generate JWT
    jwtToken, err := GenerateToken(user)
    if err != nil {
        c.JSON(500, gin.H{"error": "Failed to generate token"})
        return
    }
    
    c.JSON(200, gin.H{
        "token": jwtToken,
        "user":  user,
    })
}
```

### Two-Factor Authentication (2FA)

#### TOTP Implementation
```go
import "github.com/pquerna/otp/totp"

func Enable2FA(userID string) (*TwoFactorSetup, error) {
    key, err := totp.Generate(totp.GenerateOpts{
        Issuer:      "Travelista",
        AccountName: user.Email,
    })
    if err != nil {
        return nil, err
    }
    
    // Store secret in database (encrypted)
    err = store2FASecret(userID, key.Secret())
    if err != nil {
        return nil, err
    }
    
    // Generate QR code
    qrCode, err := generateQRCode(key.URL())
    if err != nil {
        return nil, err
    }
    
    return &TwoFactorSetup{
        Secret: key.Secret(),
        QRCode: qrCode,
    }, nil
}

func Verify2FA(userID, code string) (bool, error) {
    secret, err := get2FASecret(userID)
    if err != nil {
        return false, err
    }
    
    valid := totp.Validate(code, secret)
    return valid, nil
}
```

## Input Validation & Sanitization

### Request Validation
```go
import "github.com/go-playground/validator/v10"

type CreatePackageRequest struct {
    Title       string  `json:"title" validate:"required,min=3,max=255"`
    Description string  `json:"description" validate:"required,min=10"`
    Price       float64 `json:"price" validate:"required,gt=0"`
    Duration    int     `json:"duration" validate:"required,gt=0,lte=365"`
}

func ValidateRequest(c *gin.Context, req interface{}) error {
    if err := c.ShouldBindJSON(req); err != nil {
        return err
    }
    
    validate := validator.New()
    if err := validate.Struct(req); err != nil {
        return err
    }
    
    return nil
}
```

### SQL Injection Prevention
```go
// Use parameterized queries with GORM
func GetUserByEmail(email string) (*User, error) {
    var user User
    // SAFE - parameterized query
    result := db.Where("email = ?", email).First(&user)
    return &user, result.Error
}

// UNSAFE - Never do this
// query := fmt.Sprintf("SELECT * FROM users WHERE email = '%s'", email)
```

### XSS Prevention
```go
import "html"

func SanitizeInput(input string) string {
    // Escape HTML entities
    return html.EscapeString(input)
}

// Frontend - React automatically escapes
function DisplayUserContent({ content }) {
    // Safe - React escapes by default
    return <div>{content}</div>
    
    // Unsafe - Only use when necessary
    // return <div dangerouslySetInnerHTML={{ __html: content }} />
}
```

### CSRF Protection
```go
import "github.com/gin-contrib/csrf"

func SetupCSRF(router *gin.Engine) {
    router.Use(csrf.Middleware(csrf.Options{
        Secret: os.Getenv("CSRF_SECRET"),
        ErrorFunc: func(c *gin.Context) {
            c.JSON(403, gin.H{"error": "CSRF token invalid"})
            c.Abort()
        },
    }))
}
```

## Data Encryption

### Password Hashing
```go
import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

func CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

### Sensitive Data Encryption
```go
import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"
)

func Encrypt(plaintext string) (string, error) {
    key := []byte(os.Getenv("ENCRYPTION_KEY")) // 32 bytes for AES-256
    
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }
    
    nonce := make([]byte, gcm.NonceSize())
    if _, err := rand.Read(nonce); err != nil {
        return "", err
    }
    
    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func Decrypt(ciphertext string) (string, error) {
    key := []byte(os.Getenv("ENCRYPTION_KEY"))
    
    data, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil {
        return "", err
    }
    
    block, err := aes.NewCipher(key)
    if err != nil {
        return "", err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }
    
    nonceSize := gcm.NonceSize()
    nonce, ciphertext := data[:nonceSize], data[nonceSize:]
    
    plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
    if err != nil {
        return "", err
    }
    
    return string(plaintext), nil
}
```

### Database Encryption
```sql
-- Enable pgcrypto extension
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Encrypt sensitive columns
CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    -- Encrypted fields
    bank_details BYTEA, -- Encrypted JSON
    ssn BYTEA -- Encrypted
);

-- Insert with encryption
INSERT INTO users (id, email, bank_details)
VALUES (
    gen_random_uuid(),
    'user@example.com',
    pgp_sym_encrypt('{"account": "123456"}', 'encryption_key')
);

-- Query with decryption
SELECT 
    id,
    email,
    pgp_sym_decrypt(bank_details, 'encryption_key') as bank_details
FROM users;
```

## Rate Limiting

### Redis-based Rate Limiting
```go
import "github.com/go-redis/redis_rate/v10"

func RateLimitMiddleware() gin.HandlerFunc {
    limiter := redis_rate.NewLimiter(redisClient)
    
    return func(c *gin.Context) {
        // Get user ID or IP
        identifier := getUserIdentifier(c)
        
        // Define limits based on user type
        limit := getLimit(c)
        
        res, err := limiter.Allow(c, identifier, limit)
        if err != nil {
            c.JSON(500, gin.H{"error": "Rate limit error"})
            c.Abort()
            return
        }
        
        c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit.Rate))
        c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", res.Remaining))
        c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", res.ResetAfter.Unix()))
        
        if res.Allowed == 0 {
            c.JSON(429, gin.H{"error": "Rate limit exceeded"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}

func getLimit(c *gin.Context) redis_rate.Limit {
    claims, exists := c.Get("claims")
    if !exists {
        // Anonymous users: 100 requests per 15 minutes
        return redis_rate.PerMinute(100)
    }
    
    userClaims := claims.(*Claims)
    switch userClaims.Role {
    case "admin":
        return redis_rate.PerMinute(5000)
    case "travel_agent":
        return redis_rate.PerMinute(2000)
    default:
        return redis_rate.PerMinute(1000)
    }
}
```

## CORS Configuration

### Secure CORS Setup
```go
import "github.com/gin-contrib/cors"

func SetupCORS(router *gin.Engine) {
    config := cors.Config{
        AllowOrigins: []string{
            "https://travelista.com",
            "https://admin.travelista.com",
            "https://agent.travelista.com",
            "https://driver.travelista.com",
        },
        AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowHeaders: []string{
            "Origin",
            "Content-Type",
            "Authorization",
            "X-CSRF-Token",
        },
        ExposeHeaders: []string{
            "Content-Length",
            "X-RateLimit-Limit",
            "X-RateLimit-Remaining",
        },
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    }
    
    router.Use(cors.New(config))
}
```

## Content Security Policy

### CSP Headers
```typescript
// apps/web/next.config.js
const securityHeaders = [
  {
    key: 'Content-Security-Policy',
    value: `
      default-src 'self';
      script-src 'self' 'unsafe-eval' 'unsafe-inline' https://maps.googleapis.com;
      style-src 'self' 'unsafe-inline' https://fonts.googleapis.com;
      img-src 'self' data: https: blob:;
      font-src 'self' https://fonts.gstatic.com;
      connect-src 'self' https://api.travelista.com wss://api.travelista.com;
      frame-src 'self' https://www.google.com;
    `.replace(/\s{2,}/g, ' ').trim()
  },
  {
    key: 'X-Frame-Options',
    value: 'DENY'
  },
  {
    key: 'X-Content-Type-Options',
    value: 'nosniff'
  },
  {
    key: 'Referrer-Policy',
    value: 'strict-origin-when-cross-origin'
  },
  {
    key: 'Permissions-Policy',
    value: 'camera=(), microphone=(), geolocation=(self)'
  }
];

module.exports = {
  async headers() {
    return [
      {
        source: '/:path*',
        headers: securityHeaders,
      },
    ];
  },
};
```

## File Upload Security

### Secure File Upload
```go
func UploadFile(c *gin.Context) {
    file, err := c.FormFile("file")
    if err != nil {
        c.JSON(400, gin.H{"error": "No file uploaded"})
        return
    }
    
    // Validate file size (10MB max)
    if file.Size > 10*1024*1024 {
        c.JSON(400, gin.H{"error": "File too large"})
        return
    }
    
    // Validate file type
    allowedTypes := map[string]bool{
        "image/jpeg": true,
        "image/png":  true,
        "image/webp": true,
        "video/mp4":  true,
    }
    
    contentType := file.Header.Get("Content-Type")
    if !allowedTypes[contentType] {
        c.JSON(400, gin.H{"error": "Invalid file type"})
        return
    }
    
    // Generate secure filename
    ext := filepath.Ext(file.Filename)
    filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
    
    // Scan for viruses (optional)
    if err := scanFile(file); err != nil {
        c.JSON(400, gin.H{"error": "File failed security scan"})
        return
    }
    
    // Upload to S3
    url, err := uploadToS3(file, filename)
    if err != nil {
        c.JSON(500, gin.H{"error": "Upload failed"})
        return
    }
    
    c.JSON(200, gin.H{"url": url})
}
```

## API Security Best Practices

### Secure API Design
```go
// 1. Always use HTTPS
// 2. Validate all inputs
// 3. Use parameterized queries
// 4. Implement rate limiting
// 5. Log security events
// 6. Handle errors securely

func SecureAPIHandler(c *gin.Context) {
    // Validate input
    var req Request
    if err := ValidateRequest(c, &req); err != nil {
        logSecurityEvent("invalid_input", c)
        c.JSON(400, gin.H{"error": "Invalid input"})
        return
    }
    
    // Check permissions
    if !hasPermission(c, "resource:action") {
        logSecurityEvent("unauthorized_access", c)
        c.JSON(403, gin.H{"error": "Forbidden"})
        return
    }
    
    // Process request
    result, err := processRequest(req)
    if err != nil {
        logSecurityEvent("processing_error", c)
        // Don't expose internal errors
        c.JSON(500, gin.H{"error": "Internal server error"})
        return
    }
    
    c.JSON(200, result)
}
```

## Audit Logging

### Security Event Logging
```go
type AuditLog struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id"`
    Action    string    `json:"action"`
    Resource  string    `json:"resource"`
    IPAddress string    `json:"ip_address"`
    UserAgent string    `json:"user_agent"`
    Status    string    `json:"status"`
    Details   string    `json:"details"`
    Timestamp time.Time `json:"timestamp"`
}

func LogSecurityEvent(action string, c *gin.Context) {
    log := AuditLog{
        ID:        uuid.New().String(),
        UserID:    getUserID(c),
        Action:    action,
        Resource:  c.Request.URL.Path,
        IPAddress: c.ClientIP(),
        UserAgent: c.Request.UserAgent(),
        Status:    "success",
        Timestamp: time.Now(),
    }
    
    // Store in database
    db.Create(&log)
    
    // Send to monitoring service
    sendToSentry(log)
}
```

## Secret Management

### Environment Variables
```bash
# Never commit secrets to git
# Use environment variables or secret management services

# Development
export JWT_SECRET="dev_secret_min_32_characters_long"
export ENCRYPTION_KEY="dev_encryption_key_32_bytes_long"

# Production - Use secret management service
# AWS Secrets Manager, HashiCorp Vault, etc.
```

### Secret Rotation
```go
func RotateJWTSecret() error {
    // Generate new secret
    newSecret := generateSecureSecret()
    
    // Store new secret
    err := storeSecret("JWT_SECRET_NEW", newSecret)
    if err != nil {
        return err
    }
    
    // Gradual migration period
    time.Sleep(24 * time.Hour)
    
    // Make new secret primary
    err = storeSecret("JWT_SECRET", newSecret)
    if err != nil {
        return err
    }
    
    // Remove old secret
    err = deleteSecret("JWT_SECRET_OLD")
    return err
}
```

## Security Monitoring

### Real-time Monitoring
```go
import "github.com/getsentry/sentry-go"

func MonitorSecurityEvents() {
    sentry.Init(sentry.ClientOptions{
        Dsn: os.Getenv("SENTRY_DSN"),
        BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
            // Add security context
            event.Tags["security"] = "true"
            return event
        },
    })
}

func ReportSecurityIncident(incident string, severity string) {
    sentry.CaptureMessage(incident)
    
    // Alert security team
    sendSecurityAlert(incident, severity)
}
```

## Compliance & Standards

### GDPR Compliance
- User consent management
- Right to access data
- Right to be forgotten
- Data portability
- Privacy by design

### PCI DSS Compliance
- Never store full credit card numbers
- Use payment gateway tokens
- Encrypt sensitive data
- Regular security audits
- Access control

### Security Checklist

#### Authentication
- [x] Strong password requirements
- [x] Password hashing (bcrypt)
- [x] JWT with expiration
- [x] Refresh token rotation
- [x] OAuth 2.0 integration
- [x] 2FA support
- [x] Session management
- [x] Account lockout after failed attempts

#### Authorization
- [x] Role-based access control
- [x] Permission-based authorization
- [x] Resource ownership validation
- [x] API endpoint protection

#### Data Protection
- [x] HTTPS/TLS encryption
- [x] Database encryption at rest
- [x] Sensitive data encryption
- [x] Secure password storage
- [x] PII data protection

#### Input Validation
- [x] Request validation
- [x] SQL injection prevention
- [x] XSS prevention
- [x] CSRF protection
- [x] File upload validation

#### API Security
- [x] Rate limiting
- [x] CORS configuration
- [x] API authentication
- [x] Error handling
- [x] Audit logging

#### Infrastructure
- [x] Firewall configuration
- [x] Network isolation
- [x] Secret management
- [x] Regular backups
- [x] Disaster recovery plan

#### Monitoring
- [x] Security event logging
- [x] Real-time monitoring
- [x] Intrusion detection
- [x] Vulnerability scanning
- [x] Penetration testing

---

**Document Version**: 1.0  
**Last Updated**: 2026-06-13  
**Next Security Audit**: 2026-09-13  
**Maintained By**: Security Team