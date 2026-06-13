# Travelista - Cost Optimization Strategy

## Overview

This document outlines comprehensive cost optimization strategies for the Travelista platform across infrastructure, services, and operations.

## Cost Breakdown Estimate

### Monthly Cost Projection (MVP - 1000 Users)

| Service | Tier | Monthly Cost | Notes |
|---------|------|--------------|-------|
| **Frontend (Vercel)** | Pro | $20 | 4 projects |
| **Backend (Railway)** | Starter | $5 | Single instance |
| **Database (Neon)** | Free | $0 | 0.5GB storage |
| **Redis (Upstash)** | Free | $0 | 10K commands/day |
| **Storage (AWS S3)** | Pay-as-you-go | $5 | 50GB storage |
| **Email (SendGrid)** | Free | $0 | 100 emails/day |
| **Maps (Google)** | Free | $0 | $200 credit |
| **Monitoring (Sentry)** | Free | $0 | 5K events/month |
| **Analytics (PostHog)** | Free | $0 | 1M events/month |
| **Domain & SSL** | - | $15 | Annual/12 |
| **Total** | - | **~$45/month** | MVP stage |

### Monthly Cost Projection (Growth - 10K Users)

| Service | Tier | Monthly Cost | Notes |
|---------|------|--------------|-------|
| **Frontend (Vercel)** | Pro | $20 | 4 projects |
| **Backend (Railway)** | Pro | $20 | 2 instances |
| **Database (Neon)** | Pro | $19 | 10GB storage |
| **Redis (Upstash)** | Pay-as-you-go | $10 | 1M commands/day |
| **Storage (AWS S3)** | Pay-as-you-go | $25 | 500GB storage |
| **CDN (CloudFront)** | Pay-as-you-go | $15 | 1TB transfer |
| **Email (SendGrid)** | Essentials | $20 | 50K emails/month |
| **SMS (Twilio)** | Pay-as-you-go | $50 | 5K SMS/month |
| **Maps (Google)** | Pay-as-you-go | $50 | After free credit |
| **Payment Gateway** | Transaction fees | $100 | 2% of GMV |
| **Monitoring (Sentry)** | Team | $26 | 50K events/month |
| **Analytics (PostHog)** | Paid | $0 | Still in free tier |
| **Domain & SSL** | - | $15 | Annual/12 |
| **Total** | - | **~$370/month** | Growth stage |

### Monthly Cost Projection (Scale - 100K Users)

| Service | Tier | Monthly Cost | Notes |
|---------|------|--------------|-------|
| **Frontend (Vercel)** | Enterprise | $150 | Custom pricing |
| **Backend (AWS ECS)** | - | $200 | 4 containers |
| **Database (RDS)** | db.t3.large | $150 | Multi-AZ |
| **Redis (ElastiCache)** | cache.t3.medium | $50 | Single node |
| **Storage (S3)** | - | $100 | 2TB storage |
| **CDN (CloudFront)** | - | $80 | 5TB transfer |
| **Email (SendGrid)** | Pro | $90 | 500K emails/month |
| **SMS (Twilio)** | - | $200 | 20K SMS/month |
| **Maps (Google)** | - | $200 | High usage |
| **Payment Gateway** | - | $1000 | 2% of GMV |
| **Monitoring (Sentry)** | Business | $99 | 500K events/month |
| **Analytics (PostHog)** | Scale | $450 | 10M events/month |
| **Load Balancer** | ALB | $25 | Application LB |
| **Domain & SSL** | - | $15 | Annual/12 |
| **Total** | - | **~$2,809/month** | Scale stage |

## Infrastructure Optimization

### 1. Compute Resources

#### Right-Sizing
```yaml
# Development
- CPU: 0.5 vCPU
- Memory: 512MB
- Cost: $5/month

# Production (Initial)
- CPU: 1 vCPU
- Memory: 2GB
- Cost: $20/month

# Production (Scale)
- CPU: 2 vCPU
- Memory: 4GB
- Auto-scaling: 2-10 instances
- Cost: $200-1000/month
```

#### Auto-Scaling Strategy
```go
// apps/api/config/autoscaling.go
type AutoScalingConfig struct {
    MinInstances     int
    MaxInstances     int
    TargetCPU        float64
    TargetMemory     float64
    ScaleUpCooldown  time.Duration
    ScaleDownCooldown time.Duration
}

var config = AutoScalingConfig{
    MinInstances:     2,
    MaxInstances:     10,
    TargetCPU:        70.0,  // Scale up at 70% CPU
    TargetMemory:     80.0,  // Scale up at 80% memory
    ScaleUpCooldown:  2 * time.Minute,
    ScaleDownCooldown: 5 * time.Minute,
}
```

#### Serverless Functions
```typescript
// Use Vercel Edge Functions for lightweight operations
// apps/web/app/api/health/route.ts
export const runtime = 'edge';

export async function GET() {
  return Response.json({ status: 'healthy' });
}

// Cost: $0 (included in Vercel plan)
```

### 2. Database Optimization

#### Connection Pooling
```go
// apps/api/internal/database/postgres.go
func InitDB() *gorm.DB {
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    
    sqlDB, _ := db.DB()
    
    // Optimize connection pool
    sqlDB.SetMaxIdleConns(10)           // Reduce idle connections
    sqlDB.SetMaxOpenConns(100)          // Limit max connections
    sqlDB.SetConnMaxLifetime(time.Hour) // Recycle connections
    
    return db
}
```

#### Query Optimization
```go
// Use indexes effectively
type Package struct {
    ID            string `gorm:"primaryKey"`
    DestinationID string `gorm:"index:idx_destination"` // Index for frequent queries
    AgentID       string `gorm:"index:idx_agent"`
    Price         float64 `gorm:"index:idx_price"`
    CreatedAt     time.Time `gorm:"index:idx_created_at"`
}

// Use select to fetch only needed fields
db.Select("id", "title", "price").Find(&packages)

// Use pagination
db.Limit(20).Offset(page * 20).Find(&packages)

// Use joins instead of N+1 queries
db.Preload("Destination").Preload("Agent").Find(&packages)
```

#### Read Replicas
```go
// Use read replicas for read-heavy operations
func (r *Repository) GetPackages() ([]Package, error) {
    var packages []Package
    
    // Use read replica for queries
    err := r.readDB.Find(&packages).Error
    return packages, err
}

func (r *Repository) CreatePackage(pkg *Package) error {
    // Use primary for writes
    return r.writeDB.Create(pkg).Error
}
```

#### Data Archival
```sql
-- Archive old data to reduce database size
-- Move bookings older than 2 years to archive table
INSERT INTO bookings_archive
SELECT * FROM bookings
WHERE created_at < NOW() - INTERVAL '2 years';

DELETE FROM bookings
WHERE created_at < NOW() - INTERVAL '2 years';

-- Vacuum to reclaim space
VACUUM FULL bookings;
```

### 3. Caching Strategy

#### Multi-Layer Caching
```go
// Layer 1: In-memory cache (fastest, most expensive)
var memoryCache = cache.New(5*time.Minute, 10*time.Minute)

// Layer 2: Redis cache (fast, moderate cost)
var redisClient = redis.NewClient(&redis.Options{
    Addr: os.Getenv("REDIS_URL"),
})

// Layer 3: CDN cache (for static content)
// Configured in CloudFront/Vercel

func GetPackage(id string) (*Package, error) {
    // Check memory cache
    if cached, found := memoryCache.Get(id); found {
        return cached.(*Package), nil
    }
    
    // Check Redis cache
    cached, err := redisClient.Get(ctx, "package:"+id).Result()
    if err == nil {
        var pkg Package
        json.Unmarshal([]byte(cached), &pkg)
        memoryCache.Set(id, &pkg, cache.DefaultExpiration)
        return &pkg, nil
    }
    
    // Fetch from database
    var pkg Package
    db.First(&pkg, "id = ?", id)
    
    // Cache in Redis
    data, _ := json.Marshal(pkg)
    redisClient.Set(ctx, "package:"+id, data, 5*time.Minute)
    
    // Cache in memory
    memoryCache.Set(id, &pkg, cache.DefaultExpiration)
    
    return &pkg, nil
}
```

#### Cache Invalidation
```go
func UpdatePackage(id string, updates map[string]interface{}) error {
    // Update database
    err := db.Model(&Package{}).Where("id = ?", id).Updates(updates).Error
    if err != nil {
        return err
    }
    
    // Invalidate caches
    memoryCache.Delete(id)
    redisClient.Del(ctx, "package:"+id)
    
    return nil
}
```

### 4. Storage Optimization

#### Image Optimization
```go
import "github.com/disintegration/imaging"

func OptimizeImage(file io.Reader) ([]byte, error) {
    img, err := imaging.Decode(file)
    if err != nil {
        return nil, err
    }
    
    // Resize if too large
    if img.Bounds().Dx() > 1920 {
        img = imaging.Resize(img, 1920, 0, imaging.Lanczos)
    }
    
    // Compress
    var buf bytes.Buffer
    err = imaging.Encode(&buf, img, imaging.JPEG, imaging.JPEGQuality(85))
    
    return buf.Bytes(), err
}
```

#### S3 Lifecycle Policies
```json
{
  "Rules": [
    {
      "Id": "MoveToIA",
      "Status": "Enabled",
      "Transitions": [
        {
          "Days": 90,
          "StorageClass": "STANDARD_IA"
        },
        {
          "Days": 180,
          "StorageClass": "GLACIER"
        }
      ]
    },
    {
      "Id": "DeleteOldVersions",
      "Status": "Enabled",
      "NoncurrentVersionExpiration": {
        "NoncurrentDays": 30
      }
    }
  ]
}
```

#### CDN Configuration
```javascript
// next.config.js
module.exports = {
  images: {
    domains: ['cdn.travelista.com'],
    formats: ['image/avif', 'image/webp'],
    deviceSizes: [640, 750, 828, 1080, 1200, 1920],
    imageSizes: [16, 32, 48, 64, 96, 128, 256, 384],
  },
};
```

### 5. API Optimization

#### Response Compression
```go
import "github.com/gin-contrib/gzip"

func SetupRouter() *gin.Engine {
    router := gin.Default()
    
    // Enable gzip compression
    router.Use(gzip.Gzip(gzip.DefaultCompression))
    
    return router
}
```

#### Pagination & Filtering
```go
func GetPackages(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
    
    // Limit max page size to prevent abuse
    if limit > 100 {
        limit = 100
    }
    
    offset := (page - 1) * limit
    
    var packages []Package
    var total int64
    
    query := db.Model(&Package{})
    
    // Apply filters
    if destination := c.Query("destination"); destination != "" {
        query = query.Where("destination_id = ?", destination)
    }
    
    // Get total count (cached)
    cacheKey := fmt.Sprintf("packages:count:%s", c.Request.URL.Query().Encode())
    if cached, err := redisClient.Get(ctx, cacheKey).Int64(); err == nil {
        total = cached
    } else {
        query.Count(&total)
        redisClient.Set(ctx, cacheKey, total, 5*time.Minute)
    }
    
    // Get paginated results
    query.Limit(limit).Offset(offset).Find(&packages)
    
    c.JSON(200, gin.H{
        "data": packages,
        "meta": gin.H{
            "page":       page,
            "limit":      limit,
            "total":      total,
            "totalPages": (total + int64(limit) - 1) / int64(limit),
        },
    })
}
```

#### Field Selection
```go
// Allow clients to select specific fields
func GetPackage(c *gin.Context) {
    id := c.Param("id")
    fields := c.Query("fields") // e.g., "id,title,price"
    
    var pkg Package
    query := db.Model(&Package{})
    
    if fields != "" {
        query = query.Select(fields)
    }
    
    query.First(&pkg, "id = ?", id)
    
    c.JSON(200, gin.H{"data": pkg})
}
```

## Third-Party Service Optimization

### 1. Email Service
```go
// Batch emails to reduce API calls
func SendBulkEmails(emails []Email) error {
    // SendGrid allows up to 1000 recipients per request
    batchSize := 1000
    
    for i := 0; i < len(emails); i += batchSize {
        end := i + batchSize
        if end > len(emails) {
            end = len(emails)
        }
        
        batch := emails[i:end]
        err := sendEmailBatch(batch)
        if err != nil {
            return err
        }
    }
    
    return nil
}

// Use templates to reduce payload size
func SendTemplateEmail(to, templateID string, data map[string]interface{}) error {
    // SendGrid dynamic templates
    message := mail.NewV3Mail()
    message.SetTemplateID(templateID)
    message.AddPersonalization(mail.NewPersonalization().
        AddTos(mail.NewEmail("", to)).
        SetDynamicTemplateData(data))
    
    return sendGridClient.Send(message)
}
```

### 2. SMS Service
```go
// Use SMS only for critical notifications
func SendNotification(user *User, message string, priority string) error {
    switch priority {
    case "critical":
        // Send SMS (expensive)
        return smsService.Send(user.Phone, message)
    case "high":
        // Send push notification (free)
        return pushService.Send(user.DeviceToken, message)
    default:
        // Send email (cheap)
        return emailService.Send(user.Email, message)
    }
}
```

### 3. Maps API
```typescript
// Cache geocoding results
async function geocode(address: string): Promise<Coordinates> {
  const cacheKey = `geocode:${address}`;
  
  // Check cache
  const cached = await redis.get(cacheKey);
  if (cached) {
    return JSON.parse(cached);
  }
  
  // Call API
  const result = await googleMaps.geocode({ address });
  const coords = result.data.results[0].geometry.location;
  
  // Cache for 30 days (addresses don't change)
  await redis.set(cacheKey, JSON.stringify(coords), 'EX', 30 * 24 * 60 * 60);
  
  return coords;
}

// Use static maps for thumbnails
function getStaticMapUrl(lat: number, lng: number): string {
  return `https://maps.googleapis.com/maps/api/staticmap?center=${lat},${lng}&zoom=13&size=400x300&key=${API_KEY}`;
}
```

### 4. Payment Gateway
```go
// Minimize payment gateway calls
func ProcessPayment(booking *Booking) error {
    // Create order only when user initiates payment
    // Don't create orders for abandoned carts
    
    // Use webhooks instead of polling
    // Webhooks are free, API calls cost money
    
    // Cache payment methods
    cacheKey := fmt.Sprintf("payment_methods:%s", booking.UserID)
    if cached, err := redisClient.Get(ctx, cacheKey).Result(); err == nil {
        // Use cached payment methods
        return nil
    }
    
    // Fetch from gateway
    methods, err := paymentGateway.GetPaymentMethods(booking.UserID)
    if err != nil {
        return err
    }
    
    // Cache for 1 hour
    data, _ := json.Marshal(methods)
    redisClient.Set(ctx, cacheKey, data, time.Hour)
    
    return nil
}
```

## Monitoring & Alerting

### Cost Monitoring
```go
// Track API usage
func TrackAPIUsage(service string, operation string) {
    key := fmt.Sprintf("api_usage:%s:%s:%s", 
        service, 
        operation, 
        time.Now().Format("2006-01-02"))
    
    redisClient.Incr(ctx, key)
    redisClient.Expire(ctx, key, 7*24*time.Hour)
}

// Alert on high usage
func CheckUsageAlerts() {
    services := []string{"sendgrid", "twilio", "google_maps"}
    
    for _, service := range services {
        key := fmt.Sprintf("api_usage:%s:*:%s", 
            service, 
            time.Now().Format("2006-01-02"))
        
        count, _ := redisClient.Get(ctx, key).Int64()
        
        threshold := getThreshold(service)
        if count > threshold {
            sendAlert(fmt.Sprintf("High usage for %s: %d calls", service, count))
        }
    }
}
```

### Budget Alerts
```yaml
# AWS Budget Alert
Budget:
  Name: TravelistaMonthlyCost
  BudgetLimit:
    Amount: 500
    Unit: USD
  TimeUnit: MONTHLY
  Notifications:
    - NotificationType: ACTUAL
      ComparisonOperator: GREATER_THAN
      Threshold: 80
      ThresholdType: PERCENTAGE
      NotificationState: ALARM
```

## Development Cost Optimization

### 1. Use Free Tiers
- **Vercel**: Free for hobby projects
- **Railway**: $5 credit/month
- **Neon**: Free tier with 0.5GB
- **Upstash**: Free tier with 10K commands/day
- **SendGrid**: 100 emails/day free
- **Sentry**: 5K events/month free
- **PostHog**: 1M events/month free

### 2. Development Environment
```yaml
# docker-compose.yml for local development
version: '3.8'
services:
  postgres:
    image: postgres:15-alpine
    # Use alpine for smaller image size
    
  redis:
    image: redis:7-alpine
    # Use alpine for smaller image size
    
  # Don't run unnecessary services locally
  # Use cloud services for development when possible
```

### 3. CI/CD Optimization
```yaml
# .github/workflows/test.yml
jobs:
  test:
    runs-on: ubuntu-latest
    # Use caching to speed up builds
    steps:
      - uses: actions/cache@v3
        with:
          path: |
            ~/.pnpm-store
            node_modules
          key: ${{ runner.os }}-pnpm-${{ hashFiles('**/pnpm-lock.yaml') }}
      
      # Run tests in parallel
      - name: Test
        run: pnpm test --maxWorkers=4
```

## Cost Optimization Checklist

### Infrastructure
- [ ] Right-size compute resources
- [ ] Enable auto-scaling
- [ ] Use spot instances for non-critical workloads
- [ ] Implement connection pooling
- [ ] Use read replicas for read-heavy operations
- [ ] Archive old data
- [ ] Enable database query caching

### Storage
- [ ] Compress images before upload
- [ ] Use CDN for static assets
- [ ] Implement S3 lifecycle policies
- [ ] Use appropriate storage classes
- [ ] Enable CloudFront caching
- [ ] Optimize image formats (WebP, AVIF)

### API
- [ ] Implement response caching
- [ ] Enable compression
- [ ] Use pagination
- [ ] Implement rate limiting
- [ ] Batch API requests
- [ ] Use webhooks instead of polling

### Third-Party Services
- [ ] Cache API responses
- [ ] Use free tiers effectively
- [ ] Batch operations
- [ ] Monitor usage
- [ ] Set up billing alerts
- [ ] Use cheaper alternatives when possible

### Development
- [ ] Use local development environment
- [ ] Optimize CI/CD pipelines
- [ ] Use caching in builds
- [ ] Run tests in parallel
- [ ] Use preview deployments sparingly

## ROI Analysis

### Cost per User (Scale)
```
Monthly Cost: $2,809
Active Users: 100,000
Cost per User: $0.028

Revenue per User: $5 (average)
Profit per User: $4.97
ROI: 17,750%
```

### Break-Even Analysis
```
Fixed Costs: $2,809/month
Variable Costs: $0.028/user
Revenue per User: $5

Break-even Users: 562 users
(Fixed Costs / (Revenue - Variable Cost))
```

## Future Optimization Opportunities

### 1. Microservices
- Split monolith into microservices
- Scale services independently
- Use serverless for sporadic workloads

### 2. Edge Computing
- Use edge functions for low-latency operations
- Cache at the edge
- Reduce origin requests

### 3. Database Sharding
- Shard by user ID or region
- Distribute load across multiple databases
- Reduce single database costs

### 4. Reserved Instances
- Purchase reserved instances for predictable workloads
- Save up to 70% compared to on-demand
- Commit to 1-3 year terms

---

**Document Version**: 1.0  
**Last Updated**: 2026-06-13  
**Next Review**: 2026-09-13  
**Maintained By**: Finance & DevOps Team