# Travelista - Modern Travel Management Platform

A comprehensive, full-stack travel management and experience-sharing platform built with **Go** (backend) and **Next.js** (frontend) in a monorepo architecture.

## 🌟 Overview

Travelista is a modern travel platform that combines travel booking, trip planning, transportation management, social travel experiences, and operational tools for multiple user roles including travelers, travel agents, drivers, and administrators.

## 🚀 Key Features

### For Travelers
- 🔍 Browse and search destinations & packages
- 📅 Multi-day trip planning with itinerary builder
- 💰 Budget calculator with expense tracking
- 📱 Book trips with secure payment processing
- ⭐ Review and rate travel experiences
- 📸 Share travel stories, photos, and videos
- 💬 Real-time chat with agents and drivers
- 🗺️ Live trip tracking
- ❤️ Wishlist and favorites

### For Travel Agents
- 📦 Create and manage tour packages
- 🗓️ Itinerary management
- 🚗 Assign drivers and vehicles
- 💵 Earnings and commission tracking
- 📊 Analytics dashboard
- 💬 Respond to reviews
- 📧 Customer communication

### For Drivers
- 🚗 Accept and manage trip assignments
- 📍 GPS tracking and route management
- 💰 Earnings dashboard
- ⛽ Fuel and expense logging
- ✅ Vehicle inspection checklist
- 📱 Availability management

### For Administrators
- 👥 User and agent management
- ✅ Agent approval workflow
- 🏖️ Destination and package moderation
- 📊 Analytics and revenue reports
- 🎟️ Coupon management
- 🎫 Support ticket handling
- ⚙️ System settings

## 🏗️ Architecture

### Tech Stack

**Frontend:**
- Next.js 14+ (App Router)
- TypeScript
- Tailwind CSS
- Zustand (State Management)
- React Query (Server State)
- React Hook Form + Zod (Forms & Validation)

**Backend:**
- Go 1.21+
- Gin Framework
- PostgreSQL 15+
- Redis 7+
- JWT Authentication
- WebSocket Support

**Infrastructure:**
- Vercel (Frontend Deployment)
- Railway/Render (Backend Deployment)
- AWS S3 (Media Storage)
- Neon/Supabase (Database)
- Upstash (Redis)

**Third-Party Services:**
- Razorpay/Stripe (Payments)
- SendGrid (Email)
- Twilio (SMS)
- Google Maps/Mapbox (Maps)
- Sentry (Error Tracking)
- PostHog (Analytics)

## 📁 Project Structure

```
travelista/
├── apps/
│   ├── web/              # Main user-facing web app
│   ├── admin/            # Admin dashboard
│   ├── agent-portal/     # Travel agent portal
│   ├── driver-app/       # Driver application
│   └── api/              # Go backend API
├── packages/
│   ├── ui/               # Shared UI components
│   ├── types/            # Shared TypeScript types
│   ├── utils/            # Shared utilities
│   ├── config/           # Shared configuration
│   └── api-client/       # API client library
├── infrastructure/
│   ├── docker/           # Docker configurations
│   ├── kubernetes/       # K8s manifests
│   └── terraform/        # Infrastructure as Code
├── docs/                 # Documentation
└── scripts/              # Utility scripts
```

## 🚀 Quick Start

### Prerequisites

- Node.js 18+
- Go 1.21+
- Docker & Docker Compose
- pnpm 8+

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/travelista.git
cd travelista
```

2. **Install dependencies**
```bash
pnpm install
```

3. **Set up environment variables**

Create `apps/web/.env.local`:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Create `apps/api/.env`:
```env
PORT=8080
GIN_MODE=debug
DB_HOST=localhost
DB_PORT=5432
DB_USER=travelista
DB_PASSWORD=travelista123
DB_NAME=travelista_db
DB_SSLMODE=disable
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
CORS_ALLOWED_ORIGINS=http://localhost:3000
```

4. **Start the database**
```bash
docker-compose up -d
```

5. **Start the backend API**
```bash
pnpm api
```

The API will start on `http://localhost:8080` and automatically create database tables.

6. **Start the frontend** (in a new terminal)
```bash
pnpm dev
```

The web app will start on `http://localhost:3000`.

### Testing Authentication

1. Open `http://localhost:3000`
2. Click "Sign Up" and create an account
3. You'll be redirected to the dashboard
4. Test logout and login functionality

For detailed setup instructions, see the [Setup Guide](./docs/SETUP_GUIDE.md).

## 📚 Documentation

Comprehensive documentation is available in the [`docs/`](./docs) directory:

- [**Setup Guide**](./docs/SETUP_GUIDE.md) - Complete setup and testing instructions ⭐
- [**Architecture**](./docs/ARCHITECTURE.md) - System architecture and design
- [**Database Schema**](./docs/DATABASE_SCHEMA.md) - Complete database design with ER diagrams
- [**API Documentation**](./docs/API_DOCUMENTATION.md) - RESTful API endpoints
- [**Monorepo Structure**](./docs/MONOREPO_STRUCTURE.md) - Project organization
- [**User Flows**](./docs/USER_FLOWS.md) - User journey diagrams for all roles
- [**MVP Roadmap**](./docs/MVP_ROADMAP.md) - Feature prioritization and timeline
- [**Deployment Guide**](./docs/DEPLOYMENT_GUIDE.md) - Deployment procedures
- [**Security Guide**](./docs/SECURITY_GUIDE.md) - Security implementation
- [**Integrations Guide**](./docs/INTEGRATIONS_GUIDE.md) - Third-party services
- [**Testing Strategy**](./docs/TESTING_STRATEGY.md) - Testing approach
- [**Cost Optimization**](./docs/COST_OPTIMIZATION.md) - Cost management strategies

## 🧪 Testing

### Frontend Tests
```bash
# Run all tests
pnpm test

# Run tests with coverage
pnpm test --coverage

# Run E2E tests
pnpm --filter web e2e
```

### Backend Tests
```bash
cd apps/api

# Run unit tests
go test ./...

# Run tests with coverage
go test -coverprofile=coverage.out ./...

# View coverage report
go tool cover -html=coverage.out
```

## 🚢 Deployment

### Frontend (Vercel)
```bash
# Deploy to preview
vercel

# Deploy to production
vercel --prod
```

### Backend (Railway)
```bash
# Deploy using Railway CLI
railway up

# Or push to main branch for automatic deployment
git push origin main
```

See [Deployment Guide](./docs/DEPLOYMENT_GUIDE.md) for detailed instructions.

## 🔐 Security

- JWT-based authentication
- Role-based access control (RBAC)
- OAuth 2.0 integration (Google, Apple)
- Two-factor authentication (2FA)
- Data encryption at rest and in transit
- Rate limiting and DDoS protection
- CSRF and XSS protection
- Regular security audits

See [Security Guide](./docs/SECURITY_GUIDE.md) for details.

## 📊 Monitoring

- **Error Tracking**: Sentry
- **Performance Monitoring**: New Relic / DataDog
- **Analytics**: PostHog / Google Analytics
- **Logging**: Structured JSON logs
- **Uptime Monitoring**: UptimeRobot

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](./CONTRIBUTING.md) for details.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](./LICENSE) file for details.

## 👥 Team

- **Product Manager**: [Name]
- **Tech Lead**: [Name]
- **Backend Developers**: [Names]
- **Frontend Developers**: [Names]
- **UI/UX Designer**: [Name]
- **QA Engineer**: [Name]
- **DevOps Engineer**: [Name]

## 📞 Support

- **Email**: support@travelista.com
- **Documentation**: https://docs.travelista.com
- **Issues**: https://github.com/yourusername/travelista/issues
- **Discord**: https://discord.gg/travelista

## 🗺️ Roadmap

### Phase 1: MVP (Months 1-4) 🚧
- [x] Project setup & monorepo structure
- [x] Basic home layout UI
- [x] User authentication flow (register, login, logout)
- [x] Protected dashboard
- [ ] Destination & package management
- [ ] Booking system
- [ ] Payment integration
- [ ] Agent & admin dashboards

### Phase 2: Enhanced Features (Months 5-6)
- [ ] Reviews & ratings
- [ ] Experience sharing
- [ ] Vehicle & driver management
- [ ] Social features

### Phase 3: Advanced Features (Months 7-9)
- [ ] Real-time chat & tracking
- [ ] Trip planning tools
- [ ] Budget calculator
- [ ] Advanced social features

### Phase 4: Enterprise Features (Months 10-12)
- [ ] AI recommendations
- [ ] Advanced analytics
- [ ] Microservices migration
- [ ] International expansion

See [MVP Roadmap](./docs/MVP_ROADMAP.md) for detailed timeline.

## 📈 Performance

- **Page Load Time**: < 2 seconds
- **API Response Time**: < 200ms (p95)
- **Uptime**: 99.9%
- **Code Coverage**: > 80%

## 💰 Cost Estimate

- **MVP (1K users)**: ~$45/month
- **Growth (10K users)**: ~$370/month
- **Scale (100K users)**: ~$2,809/month

See [Cost Optimization](./docs/COST_OPTIMIZATION.md) for breakdown.

## 🌍 Supported Regions

- India (Primary)
- Southeast Asia
- Middle East
- Europe (Planned)
- North America (Planned)

## 📱 Mobile Apps

- iOS App (Planned)
- Android App (Planned)
- Progressive Web App (PWA) ✅

## 🎯 Success Metrics

- **User Acquisition**: 1,000+ registered users (MVP)
- **Agent Onboarding**: 50+ verified agents (MVP)
- **Packages**: 200+ active packages (MVP)
- **Bookings**: 100+ completed bookings (MVP)
- **Revenue**: ₹10,00,000+ GMV (MVP)

## 🙏 Acknowledgments

- [Next.js](https://nextjs.org/) - React framework
- [Go](https://golang.org/) - Backend language
- [Vercel](https://vercel.com/) - Frontend hosting
- [Railway](https://railway.app/) - Backend hosting
- All open-source contributors

## 📜 Changelog

See [CHANGELOG.md](./CHANGELOG.md) for version history.

---

**Built with ❤️ by the Travelista Team**

**Version**: 1.0.0  
**Last Updated**: 2026-06-13  
**Status**: In Development 🚧