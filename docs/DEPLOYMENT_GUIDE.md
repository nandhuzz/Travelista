# Travelista - Deployment Guide

## Overview

This guide covers the complete deployment architecture and procedures for the Travelista platform across different environments.

## Deployment Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        Users[Users/Browsers]
        Mobile[Mobile Devices]
    end
    
    subgraph "CDN Layer"
        Vercel[Vercel Edge Network]
        Cloudflare[Cloudflare CDN]
    end
    
    subgraph "Frontend - Vercel"
        WebApp[Web App]
        AdminApp[Admin Dashboard]
        AgentApp[Agent Portal]
        DriverApp[Driver App]
    end
    
    subgraph "Backend - Railway/Render"
        API[Go API Server]
        Worker[Background Workers]
        WS[WebSocket Server]
    end
    
    subgraph "Data Layer"
        Postgres[(PostgreSQL)]
        Redis[(Redis Cache)]
        S3[AWS S3 Storage]
    end
    
    subgraph "External Services"
        Razorpay[Razorpay]
        SendGrid[SendGrid]
        Maps[Google Maps]
        Sentry[Sentry]
    end
    
    Users --> Vercel
    Mobile --> Vercel
    Vercel --> WebApp
    Vercel --> AdminApp
    Vercel --> AgentApp
    Vercel --> DriverApp
    
    WebApp --> API
    AdminApp --> API
    AgentApp --> API
    DriverApp --> API
    
    API --> Postgres
    API --> Redis
    API --> S3
    API --> Razorpay
    API --> SendGrid
    API --> Maps
    API --> Sentry
    
    Worker --> Postgres
    Worker --> Redis
    Worker --> SendGrid
    
    WS --> Redis
```

## Environment Strategy

### Development Environment
- **Purpose**: Local development and testing
- **Infrastructure**: Docker Compose
- **Database**: Local PostgreSQL
- **Cache**: Local Redis
- **Storage**: Local filesystem or MinIO
- **Domain**: localhost:3000 (web), localhost:8080 (api)

### Staging Environment
- **Purpose**: Pre-production testing and QA
- **Infrastructure**: Vercel (frontend), Railway (backend)
- **Database**: Railway PostgreSQL
- **Cache**: Railway Redis
- **Storage**: AWS S3 (staging bucket)
- **Domain**: staging.travelista.com

### Production Environment
- **Purpose**: Live production system
- **Infrastructure**: Vercel (frontend), Railway/Render (backend)
- **Database**: Neon/Supabase PostgreSQL (managed)
- **Cache**: Upstash Redis (managed)
- **Storage**: AWS S3 (production bucket)
- **Domain**: travelista.com

## Frontend Deployment (Vercel)

### Prerequisites
- Vercel account
- GitHub repository connected
- Environment variables configured

### Deployment Configuration

#### vercel.json (Web App)
```json
{
  "buildCommand": "pnpm build",
  "outputDirectory": ".next",
  "devCommand": "pnpm dev",
  "installCommand": "pnpm install",
  "framework": "nextjs",
  "regions": ["bom1"],
  "env": {
    "NEXT_PUBLIC_API_URL": "@api-url",
    "NEXT_PUBLIC_WS_URL": "@ws-url",
    "NEXT_PUBLIC_MAPBOX_TOKEN": "@mapbox-token"
  }
}
```

### Environment Variables (Vercel)
```env
# API Configuration
NEXT_PUBLIC_API_URL=https://api.travelista.com/api/v1
NEXT_PUBLIC_WS_URL=wss://api.travelista.com/ws

# Third-party Services
NEXT_PUBLIC_MAPBOX_TOKEN=pk.xxx
NEXT_PUBLIC_GOOGLE_MAPS_KEY=AIzaXXX
NEXT_PUBLIC_STRIPE_PUBLIC_KEY=pk_live_xxx
NEXT_PUBLIC_RAZORPAY_KEY=rzp_live_xxx

# Analytics
NEXT_PUBLIC_GA_ID=G-XXXXXXXXXX
NEXT_PUBLIC_SENTRY_DSN=https://xxx@sentry.io/xxx

# Feature Flags
NEXT_PUBLIC_ENABLE_SOCIAL=true
NEXT_PUBLIC_ENABLE_CHAT=true
```

### Deployment Steps

#### Automatic Deployment (Recommended)
1. Push code to GitHub
2. Vercel automatically detects changes
3. Builds and deploys to preview URL
4. Merge to main branch for production deployment

#### Manual Deployment
```bash
# Install Vercel CLI
npm i -g vercel

# Login to Vercel
vercel login

# Deploy to preview
vercel

# Deploy to production
vercel --prod
```

### Multiple Apps Deployment

#### Project Structure in Vercel
- **Project 1**: travelista-web (apps/web)
- **Project 2**: travelista-admin (apps/admin)
- **Project 3**: travelista-agent (apps/agent-portal)
- **Project 4**: travelista-driver (apps/driver-app)

#### Root Directory Configuration
Each project should specify its root directory:
- Web: `apps/web`
- Admin: `apps/admin`
- Agent: `apps/agent-portal`
- Driver: `apps/driver-app`

## Backend Deployment (Railway/Render)

### Railway Deployment

#### Prerequisites
- Railway account
- GitHub repository connected
- Railway CLI installed

#### railway.json
```json
{
  "build": {
    "builder": "DOCKERFILE",
    "dockerfilePath": "apps/api/Dockerfile"
  },
  "deploy": {
    "startCommand": "./server",
    "healthcheckPath": "/health",
    "healthcheckTimeout": 100,
    "restartPolicyType": "ON_FAILURE",
    "restartPolicyMaxRetries": 10
  }
}
```

#### Environment Variables (Railway)
```env
# Server Configuration
PORT=8080
ENV=production
API_VERSION=v1
ALLOWED_ORIGINS=https://travelista.com,https://admin.travelista.com

# Database
DATABASE_URL=postgresql://user:pass@host:5432/dbname
DB_MAX_CONNECTIONS=100
DB_MAX_IDLE_CONNECTIONS=10

# Redis
REDIS_URL=redis://default:pass@host:6379

# JWT
JWT_SECRET=your_production_jwt_secret_min_32_chars
JWT_EXPIRY=24h
REFRESH_TOKEN_EXPIRY=168h

# OAuth
GOOGLE_CLIENT_ID=xxx.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=GOCSPX-xxx
GOOGLE_REDIRECT_URL=https://api.travelista.com/auth/google/callback

# AWS
AWS_REGION=ap-south-1
AWS_ACCESS_KEY_ID=AKIAXXXXXXXX
AWS_SECRET_ACCESS_KEY=xxxxx
S3_BUCKET=travelista-production

# Email
SENDGRID_API_KEY=SG.xxxxx
FROM_EMAIL=noreply@travelista.com
FROM_NAME=Travelista

# SMS
TWILIO_ACCOUNT_SID=ACxxxxx
TWILIO_AUTH_TOKEN=xxxxx
TWILIO_PHONE_NUMBER=+1234567890

# Payment
RAZORPAY_KEY_ID=rzp_live_xxxxx
RAZORPAY_KEY_SECRET=xxxxx
STRIPE_SECRET_KEY=sk_live_xxxxx
STRIPE_WEBHOOK_SECRET=whsec_xxxxx

# Monitoring
SENTRY_DSN=https://xxx@sentry.io/xxx
LOG_LEVEL=info
```

#### Deployment Steps

##### Using Railway CLI
```bash
# Install Railway CLI
npm i -g @railway/cli

# Login
railway login

# Link project
railway link

# Deploy
railway up
```

##### Using GitHub Integration
1. Connect GitHub repository to Railway
2. Select branch (main for production)
3. Configure build settings
4. Set environment variables
5. Deploy automatically on push

### Render Deployment

#### render.yaml
```yaml
services:
  - type: web
    name: travelista-api
    env: go
    region: singapore
    plan: standard
    buildCommand: cd apps/api && go build -o server cmd/server/main.go
    startCommand: ./apps/api/server
    healthCheckPath: /health
    envVars:
      - key: PORT
        value: 8080
      - key: ENV
        value: production
      - key: DATABASE_URL
        fromDatabase:
          name: travelista-db
          property: connectionString
      - key: REDIS_URL
        fromDatabase:
          name: travelista-redis
          property: connectionString

databases:
  - name: travelista-db
    databaseName: travelista
    plan: standard
    region: singapore

  - name: travelista-redis
    plan: standard
    region: singapore
```

## Database Deployment

### PostgreSQL (Neon/Supabase)

#### Neon Setup
```bash
# Install Neon CLI
npm i -g neonctl

# Create project
neonctl projects create --name travelista

# Create database
neonctl databases create --project-id xxx --name travelista

# Get connection string
neonctl connection-string --project-id xxx
```

#### Connection String Format
```
postgresql://user:password@ep-xxx.region.aws.neon.tech/travelista?sslmode=require
```

#### Database Migration
```bash
# Install golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations
migrate -path apps/api/migrations \
  -database "postgresql://user:pass@host:5432/dbname?sslmode=require" \
  up
```

### Redis (Upstash)

#### Upstash Setup
1. Create account at upstash.com
2. Create Redis database
3. Select region (closest to backend)
4. Copy connection URL

#### Connection String Format
```
redis://default:password@region.upstash.io:6379
```

## Storage Deployment (AWS S3)

### S3 Bucket Setup

#### Create Buckets
```bash
# Production bucket
aws s3 mb s3://travelista-production --region ap-south-1

# Staging bucket
aws s3 mb s3://travelista-staging --region ap-south-1
```

#### Bucket Policy
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "PublicReadGetObject",
      "Effect": "Allow",
      "Principal": "*",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::travelista-production/*"
    }
  ]
}
```

#### CORS Configuration
```json
[
  {
    "AllowedHeaders": ["*"],
    "AllowedMethods": ["GET", "PUT", "POST", "DELETE"],
    "AllowedOrigins": ["https://travelista.com", "https://admin.travelista.com"],
    "ExposeHeaders": ["ETag"]
  }
]
```

#### CloudFront CDN Setup
```bash
# Create CloudFront distribution
aws cloudfront create-distribution \
  --origin-domain-name travelista-production.s3.ap-south-1.amazonaws.com \
  --default-root-object index.html
```

## CI/CD Pipeline

### GitHub Actions Workflow

#### .github/workflows/deploy-frontend.yml
```yaml
name: Deploy Frontend

on:
  push:
    branches: [main]
    paths:
      - 'apps/web/**'
      - 'packages/**'

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'
          
      - name: Setup pnpm
        uses: pnpm/action-setup@v2
        with:
          version: 8
          
      - name: Install dependencies
        run: pnpm install
        
      - name: Build
        run: pnpm --filter web build
        env:
          NEXT_PUBLIC_API_URL: ${{ secrets.API_URL }}
          
      - name: Deploy to Vercel
        uses: amondnet/vercel-action@v25
        with:
          vercel-token: ${{ secrets.VERCEL_TOKEN }}
          vercel-org-id: ${{ secrets.VERCEL_ORG_ID }}
          vercel-project-id: ${{ secrets.VERCEL_PROJECT_ID }}
          vercel-args: '--prod'
```

#### .github/workflows/deploy-backend.yml
```yaml
name: Deploy Backend

on:
  push:
    branches: [main]
    paths:
      - 'apps/api/**'

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
          
      - name: Run tests
        run: |
          cd apps/api
          go test ./...
          
  deploy:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Deploy to Railway
        uses: bervProject/railway-deploy@main
        with:
          railway_token: ${{ secrets.RAILWAY_TOKEN }}
          service: travelista-api
```

#### .github/workflows/test.yml
```yaml
name: Test

on:
  pull_request:
    branches: [main, develop]

jobs:
  frontend-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'
          
      - name: Setup pnpm
        uses: pnpm/action-setup@v2
        with:
          version: 8
          
      - name: Install dependencies
        run: pnpm install
        
      - name: Lint
        run: pnpm lint
        
      - name: Type check
        run: pnpm type-check
        
      - name: Test
        run: pnpm test
        
  backend-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
          
      - name: Lint
        run: |
          cd apps/api
          go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
          golangci-lint run
          
      - name: Test
        run: |
          cd apps/api
          go test -v -race -coverprofile=coverage.out ./...
          
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./apps/api/coverage.out
```

## Docker Setup

### Development Docker Compose

#### docker-compose.yml
```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: travelista
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
      
  api:
    build:
      context: .
      dockerfile: apps/api/Dockerfile
    ports:
      - "8080:8080"
    environment:
      DATABASE_URL: postgresql://postgres:postgres@postgres:5432/travelista
      REDIS_URL: redis://redis:6379
    depends_on:
      - postgres
      - redis
    volumes:
      - ./apps/api:/app
      
  web:
    build:
      context: .
      dockerfile: apps/web/Dockerfile.dev
    ports:
      - "3000:3000"
    environment:
      NEXT_PUBLIC_API_URL: http://localhost:8080/api/v1
    volumes:
      - ./apps/web:/app
      - /app/node_modules
      
volumes:
  postgres_data:
  redis_data:
```

### Production Dockerfile

#### apps/api/Dockerfile
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

# Copy source code
COPY apps/api/ ./

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server cmd/server/main.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./server"]
```

#### apps/web/Dockerfile
```dockerfile
# Dependencies stage
FROM node:18-alpine AS deps
RUN apk add --no-cache libc6-compat

WORKDIR /app

# Install pnpm
RUN npm install -g pnpm

# Copy package files
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/web/package.json ./apps/web/
COPY packages/*/package.json ./packages/

# Install dependencies
RUN pnpm install --frozen-lockfile

# Builder stage
FROM node:18-alpine AS builder

WORKDIR /app

COPY --from=deps /app/node_modules ./node_modules
COPY . .

# Build
RUN npm install -g pnpm
RUN pnpm --filter web build

# Runner stage
FROM node:18-alpine AS runner

WORKDIR /app

ENV NODE_ENV production

RUN addgroup --system --gid 1001 nodejs
RUN adduser --system --uid 1001 nextjs

COPY --from=builder /app/apps/web/public ./apps/web/public
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/static ./apps/web/.next/static

USER nextjs

EXPOSE 3000

ENV PORT 3000

CMD ["node", "apps/web/server.js"]
```

## Monitoring & Logging

### Sentry Setup
```javascript
// apps/web/sentry.client.config.js
import * as Sentry from '@sentry/nextjs';

Sentry.init({
  dsn: process.env.NEXT_PUBLIC_SENTRY_DSN,
  environment: process.env.NODE_ENV,
  tracesSampleRate: 1.0,
});
```

### Backend Logging
```go
// apps/api/internal/utils/logger.go
import (
    "github.com/sirupsen/logrus"
    "github.com/getsentry/sentry-go"
)

func InitLogger() {
    logrus.SetFormatter(&logrus.JSONFormatter{})
    logrus.SetLevel(logrus.InfoLevel)
    
    sentry.Init(sentry.ClientOptions{
        Dsn: os.Getenv("SENTRY_DSN"),
        Environment: os.Getenv("ENV"),
    })
}
```

## Health Checks

### API Health Check
```go
// apps/api/internal/api/handlers/health.go
func HealthCheck(c *gin.Context) {
    c.JSON(200, gin.H{
        "status": "healthy",
        "timestamp": time.Now(),
        "version": os.Getenv("API_VERSION"),
    })
}
```

### Database Health Check
```go
func DatabaseHealthCheck(db *gorm.DB) error {
    sqlDB, err := db.DB()
    if err != nil {
        return err
    }
    return sqlDB.Ping()
}
```

## Backup & Recovery

### Database Backup Script
```bash
#!/bin/bash
# scripts/backup-db.sh

DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_DIR="/backups"
DB_NAME="travelista"

# Create backup
pg_dump $DATABASE_URL > $BACKUP_DIR/backup_$DATE.sql

# Compress
gzip $BACKUP_DIR/backup_$DATE.sql

# Upload to S3
aws s3 cp $BACKUP_DIR/backup_$DATE.sql.gz s3://travelista-backups/

# Keep only last 30 days
find $BACKUP_DIR -name "backup_*.sql.gz" -mtime +30 -delete
```

### Automated Backup (Cron)
```bash
# Run daily at 2 AM
0 2 * * * /scripts/backup-db.sh
```

## SSL/TLS Configuration

### Vercel (Automatic)
- Vercel automatically provisions SSL certificates
- Supports custom domains
- Auto-renewal

### Railway (Automatic)
- Railway provides SSL for custom domains
- Automatic certificate management

## Domain Configuration

### DNS Records
```
# A Records
@           A       76.76.21.21 (Vercel)
api         A       railway-ip

# CNAME Records
www         CNAME   cname.vercel-dns.com
admin       CNAME   cname.vercel-dns.com
agent       CNAME   cname.vercel-dns.com
driver      CNAME   cname.vercel-dns.com
```

## Performance Optimization

### CDN Configuration
- Enable Vercel Edge Network
- Configure CloudFront for S3
- Set appropriate cache headers
- Enable compression

### Database Optimization
- Connection pooling
- Read replicas for read-heavy operations
- Proper indexing
- Query optimization

### Caching Strategy
- Redis for session storage
- API response caching
- Static asset caching
- Browser caching headers

## Rollback Procedures

### Frontend Rollback (Vercel)
```bash
# List deployments
vercel ls

# Rollback to previous deployment
vercel rollback [deployment-url]
```

### Backend Rollback (Railway)
```bash
# List deployments
railway status

# Rollback to previous deployment
railway rollback [deployment-id]
```

### Database Rollback
```bash
# Rollback migration
migrate -path apps/api/migrations \
  -database $DATABASE_URL \
  down 1
```

## Troubleshooting

### Common Issues

#### Frontend Build Failures
- Check environment variables
- Verify dependencies
- Check build logs in Vercel

#### Backend Deployment Issues
- Verify database connection
- Check environment variables
- Review Railway/Render logs

#### Database Connection Issues
- Verify connection string
- Check firewall rules
- Verify SSL mode

---

**Document Version**: 1.0  
**Last Updated**: 2026-06-13  
**Maintained By**: DevOps Team