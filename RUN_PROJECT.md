# 🚀 Travelista - Quick Start Guide

This guide will help you get the Travelista project running in minutes!

## Prerequisites

Make sure you have these installed:
- **Node.js** 18+ ([Download](https://nodejs.org/))
- **Go** 1.21+ ([Download](https://go.dev/dl/))
- **Docker Desktop** ([Download](https://www.docker.com/products/docker-desktop/))
- **pnpm** 8+ (Install: `npm install -g pnpm`)

## 🎯 Quick Start (5 Steps)

### Step 1: Start Database

```bash
# Start PostgreSQL and Redis using Docker
docker-compose up -d

# Verify containers are running
docker ps
```

You should see `travelista-postgres` and `travelista-redis` running.

### Step 2: Set Up Backend (Go API)

```bash
# Navigate to API directory
cd apps/api

# Copy environment file
cp .env.example .env

# Install Go dependencies
go mod download

# Run the API server
go run cmd/server/main.go
```

The API will start on **http://localhost:8080**

You should see:
```
Database connected successfully
Database tables initialized successfully
Server starting on port 8080 in development mode
```

### Step 3: Set Up Frontend (Next.js)

Open a **new terminal** and run:

```bash
# Go back to root directory
cd ../..

# Install all dependencies
pnpm install

# Copy environment file
cp apps/web/.env.example apps/web/.env.local

# Start the web app
pnpm web
```

The web app will start on **http://localhost:3000**

### Step 4: Test the Application

1. **Open your browser**: http://localhost:3000
2. **You should see**: The Travelista home page with:
   - Header with navigation
   - Hero section with search
   - Featured destinations
   - Popular packages
   - How it works section
   - Testimonials
   - Footer

3. **Test API**: http://localhost:8080/health
   - Should return: `{"status":"ok","version":"v1"}`

### Step 5: Test Authentication

#### Register a New User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "phone": "1234567890"
  }'
```

#### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

You'll receive a response with a JWT token:
```json
{
  "user": {
    "id": 1,
    "email": "test@example.com",
    "first_name": "John",
    "last_name": "Doe",
    ...
  },
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

#### Get User Profile (Protected Route)

```bash
# Replace YOUR_TOKEN with the token from login response
curl -X GET http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## 📁 Project Structure

```
travelista/
├── apps/
│   ├── web/                    # Next.js Frontend (Port 3000)
│   │   ├── src/
│   │   │   ├── app/           # Pages and layouts
│   │   │   └── components/    # React components
│   │   └── package.json
│   │
│   └── api/                    # Go Backend (Port 8080)
│       ├── cmd/server/        # Main entry point
│       ├── internal/
│       │   ├── config/        # Configuration
│       │   ├── database/      # Database connection
│       │   ├── handlers/      # HTTP handlers
│       │   ├── middleware/    # Middleware
│       │   ├── models/        # Data models
│       │   └── utils/         # Utilities
│       ├── go.mod
│       └── Makefile
│
├── docker-compose.yml          # Database services
├── package.json               # Root package.json
└── pnpm-workspace.yaml        # Workspace config
```

## 🔧 Available Commands

### Root Level

```bash
# Install all dependencies
pnpm install

# Run web app
pnpm web

# Run all apps (when implemented)
pnpm dev

# Format code
pnpm format

# Lint code
pnpm lint
```

### Backend (Go API)

```bash
cd apps/api

# Run in development mode
make dev
# or
go run cmd/server/main.go

# Build binary
make build

# Run tests
make test

# Format code
make fmt

# Install dependencies
make deps
```

### Frontend (Next.js)

```bash
cd apps/web

# Development mode
pnpm dev

# Build for production
pnpm build

# Start production server
pnpm start

# Lint
pnpm lint
```

## 🌐 API Endpoints

### Public Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | Login user |

### Protected Endpoints (Require JWT Token)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/auth/me` | Get current user profile |

## 🗄️ Database

### Access PostgreSQL

```bash
# Using Docker
docker exec -it travelista-postgres psql -U postgres -d travelista

# List tables
\dt

# View users table
SELECT * FROM users;

# Exit
\q
```

### Database Schema

The `users` table is automatically created with these fields:
- `id` - Primary key
- `email` - Unique email address
- `password` - Hashed password
- `first_name` - User's first name
- `last_name` - User's last name
- `phone` - Phone number
- `role` - User role (user, agent, driver, admin)
- `is_active` - Account status
- `created_at` - Creation timestamp
- `updated_at` - Last update timestamp

## 🐛 Troubleshooting

### Port Already in Use

**Frontend (3000):**
```bash
# Kill process on port 3000
# Windows
netstat -ano | findstr :3000
taskkill /PID <PID> /F

# Mac/Linux
lsof -ti:3000 | xargs kill -9
```

**Backend (8080):**
```bash
# Kill process on port 8080
# Windows
netstat -ano | findstr :8080
taskkill /PID <PID> /F

# Mac/Linux
lsof -ti:8080 | xargs kill -9
```

### Database Connection Error

```bash
# Check if PostgreSQL is running
docker ps

# Restart PostgreSQL
docker-compose restart postgres

# View logs
docker logs travelista-postgres
```

### TypeScript Errors in Frontend

```bash
# Install dependencies
pnpm install

# Clear Next.js cache
cd apps/web
rm -rf .next
pnpm dev
```

### Go Module Errors

```bash
cd apps/api

# Clean and reinstall
go clean -modcache
go mod download
go mod tidy
```

## 🔄 Stopping the Project

```bash
# Stop frontend (Ctrl+C in terminal)

# Stop backend (Ctrl+C in terminal)

# Stop Docker containers
docker-compose down

# Stop and remove volumes (WARNING: Deletes all data)
docker-compose down -v
```

## 📝 Environment Variables

### Backend (.env)
```env
PORT=8080
ENV=development
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=travelista
JWT_SECRET=your-secret-key
```

### Frontend (.env.local)
```env
NEXT_PUBLIC_APP_URL=http://localhost:3000
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

## ✅ Verification Checklist

- [ ] Docker containers running (`docker ps`)
- [ ] Backend API running on port 8080
- [ ] Frontend running on port 3000
- [ ] Can access http://localhost:3000
- [ ] Can access http://localhost:8080/health
- [ ] Can register a new user
- [ ] Can login with credentials
- [ ] Can access protected route with token

## 🎉 Next Steps

Now that your project is running:

1. **Explore the UI**: Navigate through the home page
2. **Test Authentication**: Try the login page at `/login`
3. **Check API**: Test endpoints with Postman or curl
4. **Read Documentation**: Check `docs/` folder for detailed info
5. **Start Developing**: Add new features!

## 📚 Additional Resources

- [Next.js Documentation](https://nextjs.org/docs)
- [Go Documentation](https://go.dev/doc/)
- [Gin Framework](https://gin-gonic.com/docs/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)

## 🆘 Need Help?

- Check `SETUP_GUIDE.md` for detailed setup instructions
- Review `docs/` folder for architecture and API documentation
- Create an issue on GitHub
- Contact the development team

---

**Happy Coding! 🚀**