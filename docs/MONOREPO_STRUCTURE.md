# Travelista - Monorepo Structure

## Overview

This document outlines the complete monorepo structure for the Travelista platform using a modern monorepo architecture with clear separation of concerns.

## Directory Structure

```
travelista/
├── .github/                          # GitHub specific files
│   ├── workflows/                    # GitHub Actions CI/CD
│   │   ├── ci.yml                   # Continuous Integration
│   │   ├── deploy-frontend.yml      # Frontend deployment
│   │   ├── deploy-backend.yml       # Backend deployment
│   │   └── test.yml                 # Automated testing
│   ├── ISSUE_TEMPLATE/              # Issue templates
│   └── PULL_REQUEST_TEMPLATE.md     # PR template
│
├── apps/                             # Application packages
│   ├── web/                         # Main user-facing web app
│   │   ├── public/                  # Static assets
│   │   ├── src/
│   │   │   ├── app/                # Next.js App Router
│   │   │   │   ├── (auth)/         # Auth routes group
│   │   │   │   │   ├── login/
│   │   │   │   │   ├── register/
│   │   │   │   │   └── layout.tsx
│   │   │   │   ├── (dashboard)/    # Dashboard routes group
│   │   │   │   │   ├── bookings/
│   │   │   │   │   ├── profile/
│   │   │   │   │   ├── wishlist/
│   │   │   │   │   └── layout.tsx
│   │   │   │   ├── destinations/
│   │   │   │   ├── packages/
│   │   │   │   ├── experiences/
│   │   │   │   ├── api/            # API routes
│   │   │   │   ├── layout.tsx
│   │   │   │   ├── page.tsx
│   │   │   │   └── error.tsx
│   │   │   ├── components/         # React components
│   │   │   │   ├── ui/            # Reusable UI components
│   │   │   │   ├── features/      # Feature-specific components
│   │   │   │   ├── layouts/       # Layout components
│   │   │   │   └── shared/        # Shared components
│   │   │   ├── lib/               # Utility functions
│   │   │   ├── hooks/             # Custom React hooks
│   │   │   ├── store/             # Zustand stores
│   │   │   ├── styles/            # Global styles
│   │   │   └── types/             # TypeScript types
│   │   ├── .env.local
│   │   ├── .env.example
│   │   ├── next.config.js
│   │   ├── tailwind.config.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   ├── admin/                       # Admin dashboard
│   │   ├── public/
│   │   ├── src/
│   │   │   ├── app/
│   │   │   │   ├── (dashboard)/
│   │   │   │   │   ├── users/
│   │   │   │   │   ├── agents/
│   │   │   │   │   ├── drivers/
│   │   │   │   │   ├── bookings/
│   │   │   │   │   ├── packages/
│   │   │   │   │   ├── vehicles/
│   │   │   │   │   ├── analytics/
│   │   │   │   │   ├── support/
│   │   │   │   │   ├── settings/
│   │   │   │   │   └── layout.tsx
│   │   │   │   ├── layout.tsx
│   │   │   │   └── page.tsx
│   │   │   ├── components/
│   │   │   ├── lib/
│   │   │   ├── hooks/
│   │   │   ├── store/
│   │   │   └── types/
│   │   ├── next.config.js
│   │   ├── tailwind.config.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   ├── agent-portal/                # Travel agent portal
│   │   ├── public/
│   │   ├── src/
│   │   │   ├── app/
│   │   │   │   ├── (dashboard)/
│   │   │   │   │   ├── packages/
│   │   │   │   │   ├── bookings/
│   │   │   │   │   ├── earnings/
│   │   │   │   │   ├── reviews/
│   │   │   │   │   └── layout.tsx
│   │   │   │   ├── layout.tsx
│   │   │   │   └── page.tsx
│   │   │   ├── components/
│   │   │   ├── lib/
│   │   │   └── types/
│   │   ├── next.config.js
│   │   ├── tailwind.config.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   ├── driver-app/                  # Driver mobile/web app
│   │   ├── public/
│   │   ├── src/
│   │   │   ├── app/
│   │   │   │   ├── (dashboard)/
│   │   │   │   │   ├── trips/
│   │   │   │   │   ├── earnings/
│   │   │   │   │   ├── expenses/
│   │   │   │   │   ├── vehicle/
│   │   │   │   │   └── layout.tsx
│   │   │   │   ├── layout.tsx
│   │   │   │   └── page.tsx
│   │   │   ├── components/
│   │   │   ├── lib/
│   │   │   └── types/
│   │   ├── next.config.js
│   │   ├── tailwind.config.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   └── api/                         # Go backend API
│       ├── cmd/
│       │   ├── server/             # Main server entry point
│       │   │   └── main.go
│       │   ├── migrate/            # Database migrations
│       │   │   └── main.go
│       │   └── worker/             # Background workers
│       │       └── main.go
│       ├── internal/
│       │   ├── api/                # API handlers
│       │   │   ├── handlers/       # HTTP handlers
│       │   │   │   ├── auth.go
│       │   │   │   ├── users.go
│       │   │   │   ├── destinations.go
│       │   │   │   ├── packages.go
│       │   │   │   ├── bookings.go
│       │   │   │   ├── payments.go
│       │   │   │   ├── reviews.go
│       │   │   │   ├── experiences.go
│       │   │   │   ├── vehicles.go
│       │   │   │   ├── trips.go
│       │   │   │   └── chat.go
│       │   │   ├── middleware/     # HTTP middleware
│       │   │   │   ├── auth.go
│       │   │   │   ├── cors.go
│       │   │   │   ├── logger.go
│       │   │   │   ├── ratelimit.go
│       │   │   │   └── recovery.go
│       │   │   └── routes/         # Route definitions
│       │   │       └── routes.go
│       │   ├── models/             # Database models
│       │   │   ├── user.go
│       │   │   ├── destination.go
│       │   │   ├── package.go
│       │   │   ├── booking.go
│       │   │   ├── payment.go
│       │   │   ├── review.go
│       │   │   ├── experience.go
│       │   │   ├── vehicle.go
│       │   │   └── trip.go
│       │   ├── services/           # Business logic
│       │   │   ├── auth/
│       │   │   │   ├── service.go
│       │   │   │   ├── jwt.go
│       │   │   │   └── oauth.go
│       │   │   ├── user/
│       │   │   │   └── service.go
│       │   │   ├── destination/
│       │   │   │   └── service.go
│       │   │   ├── package/
│       │   │   │   └── service.go
│       │   │   ├── booking/
│       │   │   │   └── service.go
│       │   │   ├── payment/
│       │   │   │   ├── service.go
│       │   │   │   ├── razorpay.go
│       │   │   │   └── stripe.go
│       │   │   ├── notification/
│       │   │   │   ├── service.go
│       │   │   │   ├── email.go
│       │   │   │   ├── sms.go
│       │   │   │   └── push.go
│       │   │   ├── storage/
│       │   │   │   ├── service.go
│       │   │   │   └── s3.go
│       │   │   └── websocket/
│       │   │       └── service.go
│       │   ├── repository/         # Data access layer
│       │   │   ├── user.go
│       │   │   ├── destination.go
│       │   │   ├── package.go
│       │   │   ├── booking.go
│       │   │   ├── payment.go
│       │   │   └── review.go
│       │   ├── config/             # Configuration
│       │   │   └── config.go
│       │   ├── database/           # Database setup
│       │   │   ├── postgres.go
│       │   │   └── redis.go
│       │   ├── utils/              # Utility functions
│       │   │   ├── validator.go
│       │   │   ├── crypto.go
│       │   │   ├── response.go
│       │   │   └── pagination.go
│       │   └── workers/            # Background jobs
│       │       ├── email.go
│       │       ├── notification.go
│       │       └── analytics.go
│       ├── migrations/             # SQL migrations
│       │   ├── 000001_init.up.sql
│       │   ├── 000001_init.down.sql
│       │   └── ...
│       ├── tests/                  # Tests
│       │   ├── integration/
│       │   └── unit/
│       ├── docs/                   # API documentation
│       │   └── swagger.yaml
│       ├── .env.example
│       ├── Dockerfile
│       ├── go.mod
│       ├── go.sum
│       └── Makefile
│
├── packages/                        # Shared packages
│   ├── ui/                         # Shared UI components
│   │   ├── src/
│   │   │   ├── components/
│   │   │   │   ├── Button/
│   │   │   │   ├── Input/
│   │   │   │   ├── Card/
│   │   │   │   ├── Modal/
│   │   │   │   ├── Table/
│   │   │   │   ├── Form/
│   │   │   │   └── index.ts
│   │   │   ├── styles/
│   │   │   └── index.ts
│   │   ├── tailwind.config.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   ├── types/                      # Shared TypeScript types
│   │   ├── src/
│   │   │   ├── api/               # API types
│   │   │   │   ├── auth.ts
│   │   │   │   ├── user.ts
│   │   │   │   ├── destination.ts
│   │   │   │   ├── package.ts
│   │   │   │   ├── booking.ts
│   │   │   │   └── index.ts
│   │   │   ├── models/            # Database model types
│   │   │   │   ├── user.ts
│   │   │   │   ├── destination.ts
│   │   │   │   └── index.ts
│   │   │   ├── common/            # Common types
│   │   │   │   ├── pagination.ts
│   │   │   │   ├── response.ts
│   │   │   │   └── index.ts
│   │   │   └── index.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   ├── config/                     # Shared configuration
│   │   ├── src/
│   │   │   ├── constants.ts
│   │   │   ├── env.ts
│   │   │   └── index.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   ├── utils/                      # Shared utilities
│   │   ├── src/
│   │   │   ├── date.ts
│   │   │   ├── string.ts
│   │   │   ├── validation.ts
│   │   │   ├── format.ts
│   │   │   ├── api.ts
│   │   │   └── index.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   └── api-client/                 # API client library
│       ├── src/
│       │   ├── client.ts
│       │   ├── auth.ts
│       │   ├── destinations.ts
│       │   ├── packages.ts
│       │   ├── bookings.ts
│       │   ├── payments.ts
│       │   └── index.ts
│       ├── tsconfig.json
│       └── package.json
│
├── infrastructure/                  # Infrastructure as Code
│   ├── docker/
│   │   ├── docker-compose.yml      # Local development
│   │   ├── docker-compose.prod.yml # Production
│   │   ├── Dockerfile.api          # API Dockerfile
│   │   ├── Dockerfile.web          # Web Dockerfile
│   │   └── nginx.conf              # Nginx config
│   ├── kubernetes/                 # K8s manifests
│   │   ├── base/
│   │   │   ├── deployment.yaml
│   │   │   ├── service.yaml
│   │   │   ├── ingress.yaml
│   │   │   └── configmap.yaml
│   │   ├── overlays/
│   │   │   ├── development/
│   │   │   ├── staging/
│   │   │   └── production/
│   │   └── kustomization.yaml
│   ├── terraform/                  # Terraform configs
│   │   ├── modules/
│   │   │   ├── vpc/
│   │   │   ├── rds/
│   │   │   ├── redis/
│   │   │   ├── s3/
│   │   │   └── ecs/
│   │   ├── environments/
│   │   │   ├── dev/
│   │   │   ├── staging/
│   │   │   └── production/
│   │   ├── main.tf
│   │   ├── variables.tf
│   │   └── outputs.tf
│   └── scripts/                    # Deployment scripts
│       ├── deploy.sh
│       ├── backup.sh
│       └── restore.sh
│
├── docs/                           # Documentation
│   ├── ARCHITECTURE.md
│   ├── DATABASE_SCHEMA.md
│   ├── API_DOCUMENTATION.md
│   ├── DEPLOYMENT.md
│   ├── CONTRIBUTING.md
│   └── USER_FLOWS.md
│
├── scripts/                        # Utility scripts
│   ├── setup.sh                   # Initial setup
│   ├── seed-db.sh                 # Database seeding
│   ├── generate-types.sh          # Type generation
│   └── test.sh                    # Run all tests
│
├── .gitignore
├── .env.example
├── .eslintrc.js
├── .prettierrc
├── turbo.json                     # Turborepo config
├── package.json                   # Root package.json
├── pnpm-workspace.yaml            # PNPM workspace config
├── tsconfig.json                  # Root TypeScript config
└── README.md
```

## Package Manager: PNPM

Using PNPM for efficient dependency management with workspace support.

### pnpm-workspace.yaml
```yaml
packages:
  - 'apps/*'
  - 'packages/*'
```

## Turborepo Configuration

### turbo.json
```json
{
  "$schema": "https://turbo.build/schema.json",
  "globalDependencies": ["**/.env.*local"],
  "pipeline": {
    "build": {
      "dependsOn": ["^build"],
      "outputs": [".next/**", "!.next/cache/**", "dist/**"]
    },
    "lint": {
      "outputs": []
    },
    "dev": {
      "cache": false,
      "persistent": true
    },
    "test": {
      "dependsOn": ["^build"],
      "outputs": ["coverage/**"]
    },
    "type-check": {
      "dependsOn": ["^build"],
      "outputs": []
    }
  }
}
```

## Root Package.json

```json
{
  "name": "travelista",
  "version": "1.0.0",
  "private": true,
  "workspaces": [
    "apps/*",
    "packages/*"
  ],
  "scripts": {
    "dev": "turbo run dev",
    "build": "turbo run build",
    "lint": "turbo run lint",
    "test": "turbo run test",
    "type-check": "turbo run type-check",
    "format": "prettier --write \"**/*.{ts,tsx,md}\"",
    "clean": "turbo run clean && rm -rf node_modules",
    "web": "pnpm --filter web dev",
    "admin": "pnpm --filter admin dev",
    "agent": "pnpm --filter agent-portal dev",
    "driver": "pnpm --filter driver-app dev",
    "api": "cd apps/api && make dev"
  },
  "devDependencies": {
    "@types/node": "^20.0.0",
    "@typescript-eslint/eslint-plugin": "^6.0.0",
    "@typescript-eslint/parser": "^6.0.0",
    "eslint": "^8.0.0",
    "eslint-config-next": "^14.0.0",
    "eslint-config-prettier": "^9.0.0",
    "prettier": "^3.0.0",
    "turbo": "^1.10.0",
    "typescript": "^5.0.0"
  },
  "engines": {
    "node": ">=18.0.0",
    "pnpm": ">=8.0.0"
  }
}
```

## Application-Specific Configurations

### Web App (apps/web/package.json)
```json
{
  "name": "web",
  "version": "1.0.0",
  "private": true,
  "scripts": {
    "dev": "next dev",
    "build": "next build",
    "start": "next start",
    "lint": "next lint",
    "type-check": "tsc --noEmit"
  },
  "dependencies": {
    "next": "^14.0.0",
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "@tanstack/react-query": "^5.0.0",
    "zustand": "^4.4.0",
    "react-hook-form": "^7.48.0",
    "zod": "^3.22.0",
    "@hookform/resolvers": "^3.3.0",
    "axios": "^1.6.0",
    "socket.io-client": "^4.6.0",
    "mapbox-gl": "^3.0.0",
    "date-fns": "^2.30.0",
    "recharts": "^2.10.0",
    "@travelista/ui": "workspace:*",
    "@travelista/types": "workspace:*",
    "@travelista/utils": "workspace:*",
    "@travelista/api-client": "workspace:*"
  },
  "devDependencies": {
    "@types/react": "^18.2.0",
    "@types/react-dom": "^18.2.0",
    "tailwindcss": "^3.3.0",
    "autoprefixer": "^10.4.0",
    "postcss": "^8.4.0"
  }
}
```

### API (apps/api/go.mod)
```go
module github.com/travelista/api

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/golang-jwt/jwt/v5 v5.2.0
    github.com/google/uuid v1.5.0
    gorm.io/gorm v1.25.5
    gorm.io/driver/postgres v1.5.4
    github.com/go-redis/redis/v8 v8.11.5
    github.com/aws/aws-sdk-go v1.48.0
    github.com/sendgrid/sendgrid-go v3.14.0
    github.com/stripe/stripe-go/v76 v76.9.0
    github.com/gorilla/websocket v1.5.1
    golang.org/x/crypto v0.17.0
    github.com/joho/godotenv v1.5.1
)
```

## Shared Package Structure

### UI Package (packages/ui)
Reusable UI components built with React and Tailwind CSS.

**Key Components:**
- Button, Input, Select, Checkbox, Radio
- Card, Modal, Dialog, Drawer
- Table, Pagination
- Form components
- Loading states
- Toast notifications
- Avatar, Badge, Tag
- Navigation components

### Types Package (packages/types)
Shared TypeScript type definitions.

**Key Types:**
- API request/response types
- Database model types
- Common utility types
- Enum definitions
- Error types

### Utils Package (packages/utils)
Shared utility functions.

**Key Utilities:**
- Date formatting
- String manipulation
- Validation helpers
- API helpers
- Currency formatting
- File size formatting

### API Client Package (packages/api-client)
Type-safe API client for frontend apps.

**Features:**
- Axios-based HTTP client
- Request/response interceptors
- Error handling
- Type-safe endpoints
- Authentication handling

## Development Workflow

### Initial Setup
```bash
# Clone repository
git clone https://github.com/yourusername/travelista.git
cd travelista

# Install dependencies
pnpm install

# Setup environment variables
cp .env.example .env.local

# Start development servers
pnpm dev
```

### Running Individual Apps
```bash
# Web app
pnpm web

# Admin dashboard
pnpm admin

# Agent portal
pnpm agent

# Driver app
pnpm driver

# API server
pnpm api
```

### Building for Production
```bash
# Build all apps
pnpm build

# Build specific app
pnpm --filter web build
```

### Running Tests
```bash
# Run all tests
pnpm test

# Run tests for specific app
pnpm --filter web test
```

## Environment Variables

### Frontend Apps (.env.local)
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_WS_URL=ws://localhost:8080/ws
NEXT_PUBLIC_MAPBOX_TOKEN=your_mapbox_token
NEXT_PUBLIC_GOOGLE_MAPS_KEY=your_google_maps_key
NEXT_PUBLIC_STRIPE_PUBLIC_KEY=your_stripe_public_key
NEXT_PUBLIC_RAZORPAY_KEY=your_razorpay_key
```

### Backend API (.env)
```env
# Server
PORT=8080
ENV=development
API_VERSION=v1

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=travelista
DB_SSL_MODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT
JWT_SECRET=your_jwt_secret
JWT_EXPIRY=24h
REFRESH_TOKEN_EXPIRY=168h

# OAuth
GOOGLE_CLIENT_ID=your_google_client_id
GOOGLE_CLIENT_SECRET=your_google_client_secret
APPLE_CLIENT_ID=your_apple_client_id
APPLE_CLIENT_SECRET=your_apple_client_secret

# AWS
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=your_access_key
AWS_SECRET_ACCESS_KEY=your_secret_key
S3_BUCKET=travelista-media

# Email
SENDGRID_API_KEY=your_sendgrid_key
FROM_EMAIL=noreply@travelista.com

# SMS
TWILIO_ACCOUNT_SID=your_twilio_sid
TWILIO_AUTH_TOKEN=your_twilio_token
TWILIO_PHONE_NUMBER=your_twilio_number

# Payment
RAZORPAY_KEY_ID=your_razorpay_key
RAZORPAY_KEY_SECRET=your_razorpay_secret
STRIPE_SECRET_KEY=your_stripe_secret
STRIPE_WEBHOOK_SECRET=your_stripe_webhook_secret

# Maps
GOOGLE_MAPS_API_KEY=your_google_maps_key
MAPBOX_ACCESS_TOKEN=your_mapbox_token

# Monitoring
SENTRY_DSN=your_sentry_dsn
```

## Code Organization Best Practices

### Frontend
1. **Component Structure**: Use atomic design principles
2. **State Management**: Zustand for client state, React Query for server state
3. **Styling**: Tailwind CSS with custom design system
4. **Type Safety**: Strict TypeScript configuration
5. **Code Splitting**: Route-based code splitting with Next.js

### Backend
1. **Clean Architecture**: Separation of concerns (handlers, services, repositories)
2. **Dependency Injection**: Use interfaces for testability
3. **Error Handling**: Consistent error responses
4. **Logging**: Structured logging with context
5. **Testing**: Unit tests for services, integration tests for APIs

## Deployment Structure

### Vercel (Frontend)
- **Web App**: `apps/web` → vercel.com/web
- **Admin**: `apps/admin` → vercel.com/admin
- **Agent Portal**: `apps/agent-portal` → vercel.com/agent
- **Driver App**: `apps/driver-app` → vercel.com/driver

### Railway/Render (Backend)
- **API Server**: `apps/api` → api.travelista.com
- **PostgreSQL**: Managed database
- **Redis**: Managed cache

### AWS S3 (Storage)
- Media files and static assets

## Monorepo Benefits

1. **Code Sharing**: Shared packages reduce duplication
2. **Consistent Tooling**: Same linting, formatting, testing across all apps
3. **Atomic Changes**: Update types and implementations together
4. **Simplified Dependencies**: Centralized dependency management
5. **Better Collaboration**: Single repository for entire platform
6. **Faster CI/CD**: Turborepo caching and parallel execution

## Migration Path

### Phase 1: Setup
- Initialize monorepo structure
- Setup Turborepo and PNPM workspaces
- Create shared packages

### Phase 2: Frontend Apps
- Develop web app
- Develop admin dashboard
- Develop agent portal
- Develop driver app

### Phase 3: Backend API
- Implement core services
- Setup database
- Implement authentication
- Implement business logic

### Phase 4: Integration
- Connect frontend to backend
- Implement real-time features
- Setup payment integration
- Setup third-party services

### Phase 5: Deployment
- Setup CI/CD pipelines
- Deploy to production
- Setup monitoring
- Performance optimization

---

**Document Version**: 1.0  
**Last Updated**: 2026-06-13  
**Maintained By**: Development Team