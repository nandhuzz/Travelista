# Travelista - System Architecture Documentation

## Overview

Travelista is a comprehensive travel management and experience-sharing platform built with a modern tech stack:
- **Frontend**: Next.js 14+ (App Router), TypeScript, Tailwind CSS
- **Backend**: Go (Gin framework), PostgreSQL, Redis
- **Deployment**: Vercel (Frontend), Railway/Render (Backend)
- **Architecture**: Monorepo with modular microservices approach

## System Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         Client Layer                             │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   Web App    │  │  Admin Panel │  │  Mobile PWA  │          │
│  │  (Next.js)   │  │  (Next.js)   │  │  (Next.js)   │          │
│  └──────────────┘  └──────────────┘  └──────────────┘          │
└─────────────────────────────────────────────────────────────────┘
                              │
                    ┌─────────▼─────────┐
                    │   Vercel CDN      │
                    │   Edge Network    │
                    └─────────┬─────────┘
                              │
┌─────────────────────────────▼─────────────────────────────────┐
│                      API Gateway Layer                         │
│  ┌──────────────────────────────────────────────────────────┐ │
│  │  Rate Limiting │ Auth Middleware │ Request Validation    │ │
│  └──────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
┌───────▼────────┐  ┌────────▼────────┐  ┌────────▼────────┐
│  Auth Service  │  │  Core Services  │  │ Real-time Svc   │
│  - JWT/OAuth   │  │  - Bookings     │  │  - WebSocket    │
│  - Sessions    │  │  - Destinations │  │  - Tracking     │
│  - RBAC        │  │  - Vehicles     │  │  - Chat         │
└────────────────┘  │  - Payments     │  │  - Notifications│
                    │  - Reviews      │  └─────────────────┘
                    └─────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
┌───────▼────────┐  ┌────────▼────────┐  ┌────────▼────────┐
│   PostgreSQL   │  │     Redis       │  │   S3/Storage    │
│   (Primary DB) │  │   (Cache/Queue) │  │  (Media Files)  │
└────────────────┘  └─────────────────┘  └─────────────────┘
```

## Technology Stack

### Frontend Stack
- **Framework**: Next.js 14+ with App Router
- **Language**: TypeScript
- **Styling**: Tailwind CSS + shadcn/ui components
- **State Management**: Zustand (lightweight) + React Query (server state)
- **Forms**: React Hook Form + Zod validation
- **Maps**: Mapbox GL JS / Google Maps API
- **Charts**: Recharts / Chart.js
- **Real-time**: Socket.io-client
- **PWA**: next-pwa

### Backend Stack
- **Language**: Go 1.21+
- **Framework**: Gin (HTTP router)
- **ORM**: GORM (PostgreSQL)
- **Authentication**: JWT + OAuth2
- **Caching**: Redis
- **Queue**: Redis Queue / BullMQ
- **WebSocket**: gorilla/websocket
- **File Upload**: AWS S3 SDK
- **Email**: SendGrid / AWS SES
- **Payment**: Razorpay / Stripe SDK

### Database & Storage
- **Primary Database**: PostgreSQL 15+
- **Cache/Session Store**: Redis 7+
- **File Storage**: AWS S3 / Cloudflare R2
- **CDN**: Cloudflare / Vercel Edge Network
- **Search**: PostgreSQL Full-Text Search (initial) → Elasticsearch (scale)

### DevOps & Infrastructure
- **Frontend Hosting**: Vercel
- **Backend Hosting**: Railway.app / Render.com / AWS ECS
- **Database Hosting**: Neon / Supabase / AWS RDS
- **CI/CD**: GitHub Actions
- **Monitoring**: Sentry, LogRocket
- **Analytics**: PostHog / Mixpanel
- **Container**: Docker
- **Orchestration**: Docker Compose (dev) → Kubernetes (production scale)

## Core Services Architecture

### 1. Authentication Service
**Responsibilities**:
- User registration and login
- JWT token generation and validation
- OAuth integration (Google, Apple)
- Password reset and email verification
- 2FA management
- Session management
- Role-based access control

**Endpoints**:
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/oauth/google`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `POST /api/v1/auth/forgot-password`
- `POST /api/v1/auth/verify-email`
- `POST /api/v1/auth/2fa/enable`

### 2. User Management Service
**Responsibilities**:
- User profile management
- Role assignment
- User preferences
- Device management
- Activity tracking

**Endpoints**:
- `GET /api/v1/users/me`
- `PUT /api/v1/users/me`
- `GET /api/v1/users/:id`
- `PUT /api/v1/users/:id/role`
- `GET /api/v1/users/:id/devices`

### 3. Destination Service
**Responsibilities**:
- Destination CRUD operations
- Location hierarchy (country/state/city)
- Destination search and filtering
- Popular destinations
- Seasonal recommendations
- Weather integration

**Endpoints**:
- `GET /api/v1/destinations`
- `GET /api/v1/destinations/:id`
- `POST /api/v1/destinations` (Admin/Agent)
- `PUT /api/v1/destinations/:id`
- `GET /api/v1/destinations/search`
- `GET /api/v1/destinations/trending`

### 4. Package Service
**Responsibilities**:
- Tour package management
- Itinerary creation
- Pricing management
- Availability tracking
- Package search and filtering

**Endpoints**:
- `GET /api/v1/packages`
- `GET /api/v1/packages/:id`
- `POST /api/v1/packages` (Agent)
- `PUT /api/v1/packages/:id`
- `DELETE /api/v1/packages/:id`
- `GET /api/v1/packages/search`

### 5. Booking Service
**Responsibilities**:
- Booking creation and management
- Payment processing
- Booking confirmation
- Cancellation and refunds
- Booking history

**Endpoints**:
- `POST /api/v1/bookings`
- `GET /api/v1/bookings`
- `GET /api/v1/bookings/:id`
- `PUT /api/v1/bookings/:id/cancel`
- `GET /api/v1/bookings/:id/invoice`

### 6. Vehicle Management Service
**Responsibilities**:
- Vehicle inventory
- Vehicle assignment
- Maintenance tracking
- Availability management
- Driver assignment

**Endpoints**:
- `GET /api/v1/vehicles`
- `POST /api/v1/vehicles` (Admin/Agent)
- `PUT /api/v1/vehicles/:id`
- `GET /api/v1/vehicles/:id/availability`
- `POST /api/v1/vehicles/:id/assign-driver`

### 7. Driver Service
**Responsibilities**:
- Driver profile management
- Trip assignments
- Route management
- Earnings tracking
- Availability management

**Endpoints**:
- `GET /api/v1/drivers/me`
- `GET /api/v1/drivers/:id/trips`
- `PUT /api/v1/drivers/:id/availability`
- `GET /api/v1/drivers/:id/earnings`
- `POST /api/v1/drivers/:id/expenses`

### 8. Payment Service
**Responsibilities**:
- Payment processing
- Wallet management
- Refund processing
- Invoice generation
- Payment history

**Endpoints**:
- `POST /api/v1/payments/create`
- `POST /api/v1/payments/verify`
- `GET /api/v1/payments/history`
- `POST /api/v1/payments/refund`
- `GET /api/v1/wallet/balance`

### 9. Review & Rating Service
**Responsibilities**:
- Review submission
- Rating management
- Review moderation
- Review responses

**Endpoints**:
- `POST /api/v1/reviews`
- `GET /api/v1/reviews/package/:id`
- `PUT /api/v1/reviews/:id`
- `DELETE /api/v1/reviews/:id`
- `POST /api/v1/reviews/:id/response` (Agent)

### 10. Social/Experience Service
**Responsibilities**:
- Travel story creation
- Photo/video uploads
- Social interactions (likes, comments)
- User following
- Feed generation

**Endpoints**:
- `POST /api/v1/experiences`
- `GET /api/v1/experiences`
- `GET /api/v1/experiences/:id`
- `POST /api/v1/experiences/:id/like`
- `POST /api/v1/experiences/:id/comment`
- `POST /api/v1/users/:id/follow`
- `GET /api/v1/feed`

### 11. Real-time Service (WebSocket)
**Responsibilities**:
- Live chat
- Real-time notifications
- Live tracking
- Booking updates

**WebSocket Events**:
- `chat:message`
- `notification:new`
- `tracking:update`
- `booking:status`

### 12. Notification Service
**Responsibilities**:
- Push notifications
- Email notifications
- SMS notifications
- In-app notifications

**Endpoints**:
- `GET /api/v1/notifications`
- `PUT /api/v1/notifications/:id/read`
- `PUT /api/v1/notifications/read-all`
- `PUT /api/v1/notifications/preferences`

### 13. Analytics Service
**Responsibilities**:
- User analytics
- Booking analytics
- Revenue reports
- Performance metrics

**Endpoints**:
- `GET /api/v1/analytics/dashboard`
- `GET /api/v1/analytics/bookings`
- `GET /api/v1/analytics/revenue`
- `GET /api/v1/analytics/users`

### 14. Search Service
**Responsibilities**:
- Advanced search
- Filters and sorting
- Search suggestions
- Search history

**Endpoints**:
- `GET /api/v1/search`
- `GET /api/v1/search/suggestions`
- `GET /api/v1/search/history`

### 15. Media Service
**Responsibilities**:
- File uploads
- Image optimization
- Video processing
- CDN integration

**Endpoints**:
- `POST /api/v1/media/upload`
- `DELETE /api/v1/media/:id`
- `GET /api/v1/media/:id`

## Data Flow Patterns

### 1. User Registration Flow
```
User → Frontend → API Gateway → Auth Service → PostgreSQL
                                      ↓
                              Email Service → SendGrid
                                      ↓
                              Redis (Session)
```

### 2. Booking Flow
```
User → Frontend → API Gateway → Booking Service → PostgreSQL
                                      ↓
                              Payment Service → Razorpay/Stripe
                                      ↓
                              Notification Service → User
                                      ↓
                              Email Service → Confirmation Email
```

### 3. Real-time Tracking Flow
```
Driver App → WebSocket → Real-time Service → Redis Pub/Sub
                                      ↓
                              User App (WebSocket)
```

## Security Architecture

### Authentication & Authorization
- JWT-based authentication with refresh tokens
- OAuth 2.0 for social login
- Role-based access control (RBAC)
- Permission-based authorization
- API key authentication for third-party integrations

### Data Security
- Encryption at rest (database)
- Encryption in transit (TLS/SSL)
- Sensitive data hashing (passwords with bcrypt)
- PII data encryption
- Secure file uploads with virus scanning

### API Security
- Rate limiting (Redis-based)
- CORS configuration
- CSRF protection
- XSS prevention
- SQL injection prevention (parameterized queries)
- Input validation and sanitization

### Infrastructure Security
- Environment variable management
- Secret management (AWS Secrets Manager / Vault)
- Network security groups
- DDoS protection (Cloudflare)
- Regular security audits
- Dependency vulnerability scanning

## Scalability Strategy

### Horizontal Scaling
- Stateless API services
- Load balancing (Nginx / AWS ALB)
- Database read replicas
- Redis cluster for caching
- CDN for static assets

### Vertical Scaling
- Database optimization
- Query optimization
- Index optimization
- Connection pooling

### Caching Strategy
- Redis for session storage
- Redis for API response caching
- CDN for static assets
- Browser caching headers
- Database query result caching

### Performance Optimization
- Lazy loading
- Code splitting
- Image optimization (Next.js Image)
- Database indexing
- Query optimization
- Background job processing

## Monitoring & Observability

### Application Monitoring
- **Error Tracking**: Sentry
- **Performance Monitoring**: New Relic / DataDog
- **User Analytics**: PostHog / Mixpanel
- **Session Replay**: LogRocket

### Infrastructure Monitoring
- **Server Metrics**: Prometheus + Grafana
- **Database Monitoring**: PostgreSQL logs + pgAdmin
- **Redis Monitoring**: Redis Commander
- **Uptime Monitoring**: UptimeRobot / Pingdom

### Logging
- Structured logging (JSON format)
- Centralized logging (ELK Stack / CloudWatch)
- Log levels (DEBUG, INFO, WARN, ERROR)
- Request/response logging
- Audit logging

## Disaster Recovery

### Backup Strategy
- Daily automated database backups
- Point-in-time recovery
- S3 versioning for media files
- Configuration backups
- Code repository backups

### High Availability
- Multi-region deployment (future)
- Database replication
- Redis sentinel for failover
- Health checks and auto-recovery
- Circuit breaker pattern

## Development Workflow

### Environment Setup
- **Development**: Local Docker Compose
- **Staging**: Vercel Preview + Railway Staging
- **Production**: Vercel Production + Railway Production

### CI/CD Pipeline
1. Code push to GitHub
2. Automated tests (unit, integration)
3. Code quality checks (ESLint, Go lint)
4. Security scanning
5. Build and deploy to staging
6. Manual approval for production
7. Deploy to production
8. Post-deployment tests

### Version Control
- Git flow branching strategy
- Feature branches
- Pull request reviews
- Semantic versioning
- Changelog maintenance

## API Versioning Strategy

- URL-based versioning: `/api/v1/`, `/api/v2/`
- Backward compatibility for at least 2 versions
- Deprecation notices in headers
- API documentation versioning

## Third-Party Integrations

### Payment Gateways
- Razorpay (Primary for India)
- Stripe (International)

### Maps & Location
- Google Maps API
- Mapbox GL JS

### Communication
- SendGrid (Email)
- Twilio (SMS)
- Firebase Cloud Messaging (Push notifications)

### Storage
- AWS S3 / Cloudflare R2

### Analytics
- Google Analytics
- PostHog

### Social Login
- Google OAuth
- Apple Sign In

### Weather
- OpenWeatherMap API

## Cost Optimization

### Infrastructure Costs
- Use serverless where possible (Vercel Edge Functions)
- Auto-scaling based on demand
- Reserved instances for predictable workloads
- Spot instances for batch jobs
- CDN for reduced bandwidth costs

### Database Costs
- Connection pooling
- Query optimization
- Appropriate indexing
- Data archival strategy
- Read replicas for read-heavy operations

### Storage Costs
- Image compression
- Video transcoding
- S3 lifecycle policies
- CDN caching

## Future Enhancements

### Phase 2 Features
- AI-powered trip recommendations
- Voice-based trip planning
- AR destination previews
- Blockchain loyalty points
- Multi-language support
- Multi-currency support

### Technical Improvements
- GraphQL API
- Microservices migration
- Event-driven architecture
- Kubernetes orchestration
- Service mesh (Istio)
- API gateway (Kong)

## Compliance & Legal

### Data Privacy
- GDPR compliance
- Data retention policies
- Right to be forgotten
- Data export functionality
- Privacy policy implementation

### Security Compliance
- PCI DSS for payment processing
- SOC 2 compliance (future)
- Regular security audits
- Penetration testing

## Documentation

### Technical Documentation
- API documentation (Swagger/OpenAPI)
- Architecture diagrams
- Database schema documentation
- Deployment guides
- Troubleshooting guides

### User Documentation
- User guides
- FAQ
- Video tutorials
- API integration guides for partners

---

**Document Version**: 1.0  
**Last Updated**: 2026-06-13  
**Maintained By**: Development Team