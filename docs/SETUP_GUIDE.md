# Travelista Setup Guide

This guide will help you set up and run the Travelista application locally.

## Prerequisites

- **Node.js** (v18 or higher)
- **PNPM** (v8 or higher)
- **Go** (v1.21 or higher)
- **Docker** and **Docker Compose**
- **Git**

## Installation Steps

### 1. Clone the Repository

```bash
git clone <repository-url>
cd Travelista
```

### 2. Install Frontend Dependencies

```bash
pnpm install
```

This will install all dependencies for the monorepo, including the Next.js frontend.

### 3. Set Up Environment Variables

#### Frontend Environment Variables

Create `apps/web/.env.local`:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080
```

#### Backend Environment Variables

Create `apps/api/.env`:

```env
# Server Configuration
PORT=8080
GIN_MODE=debug

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=travelista
DB_PASSWORD=travelista123
DB_NAME=travelista_db
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production

# CORS Configuration
CORS_ALLOWED_ORIGINS=http://localhost:3000
```

**Important:** Change the `JWT_SECRET` to a secure random string in production.

### 4. Start the Database

Start PostgreSQL and Redis using Docker Compose:

```bash
docker-compose up -d
```

This will start:
- PostgreSQL on port 5432
- Redis on port 6379

Verify the containers are running:

```bash
docker-compose ps
```

### 5. Install Go Dependencies

Navigate to the API directory and install dependencies:

```bash
cd apps/api
go mod download
cd ../..
```

### 6. Start the Backend API

From the root directory:

```bash
pnpm api
```

Or manually:

```bash
cd apps/api
go run cmd/server/main.go
```

The API will start on `http://localhost:8080`. You should see:

```
[GIN-debug] Listening and serving HTTP on :8080
```

The database tables will be created automatically on first run.

### 7. Start the Frontend

In a new terminal, from the root directory:

```bash
pnpm dev
```

Or manually:

```bash
cd apps/web
pnpm dev
```

The frontend will start on `http://localhost:3000`.

## Testing the Authentication Flow

### 1. Access the Application

Open your browser and navigate to `http://localhost:3000`

### 2. Register a New Account

1. Click "Sign Up" in the header
2. Fill in the registration form:
   - First Name: John
   - Last Name: Doe
   - Email: john@example.com
   - Phone: +1234567890 (optional)
   - Password: password123
3. Check "I agree to the Terms of Service and Privacy Policy"
4. Click "Create account"

You should be redirected to the dashboard upon successful registration.

### 3. Test Login

1. Click "Logout" from the user menu
2. Click "Login" in the header
3. Enter your credentials:
   - Email: john@example.com
   - Password: password123
4. Click "Sign in"

You should be redirected to the dashboard.

### 4. Verify Protected Routes

1. While logged in, navigate to `/dashboard`
2. You should see your profile information and dashboard
3. Log out and try to access `/dashboard` again
4. You should be redirected to the login page

### 5. Test API Endpoints Directly

You can test the API endpoints using curl or Postman:

#### Register

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "first_name": "Test",
    "last_name": "User",
    "phone": "+1234567890"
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

Save the token from the response.

#### Get Current User (Protected)

```bash
curl -X GET http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Troubleshooting

### Database Connection Issues

If you see database connection errors:

1. Verify Docker containers are running:
   ```bash
   docker-compose ps
   ```

2. Check PostgreSQL logs:
   ```bash
   docker-compose logs postgres
   ```

3. Restart the database:
   ```bash
   docker-compose restart postgres
   ```

### Port Already in Use

If port 3000 or 8080 is already in use:

**Frontend:**
```bash
PORT=3001 pnpm dev
```

**Backend:**
Update the `PORT` in `apps/api/.env` to a different port.

### CORS Errors

If you see CORS errors in the browser console:

1. Verify the backend is running on `http://localhost:8080`
2. Check that `CORS_ALLOWED_ORIGINS` in `apps/api/.env` includes your frontend URL
3. Restart the backend after changing environment variables

### JWT Token Issues

If authentication fails with token errors:

1. Clear browser localStorage:
   ```javascript
   localStorage.clear()
   ```
2. Verify `JWT_SECRET` is set in `apps/api/.env`
3. Restart the backend

## Development Workflow

### Running Both Services

Use the root package.json scripts:

```bash
# Start frontend only
pnpm dev

# Start backend only
pnpm api

# Run both in separate terminals
pnpm dev    # Terminal 1
pnpm api    # Terminal 2
```

### Database Management

**View database:**
```bash
docker exec -it travelista-postgres psql -U travelista -d travelista_db
```

**Common SQL commands:**
```sql
-- List all tables
\dt

-- View users table
SELECT * FROM users;

-- Drop all tables (careful!)
DROP TABLE IF EXISTS users CASCADE;
```

**Reset database:**
```bash
docker-compose down -v
docker-compose up -d
```

### Hot Reload

- **Frontend:** Next.js has hot reload enabled by default
- **Backend:** Use `air` for hot reload (optional):
  ```bash
  go install github.com/cosmtrek/air@latest
  cd apps/api
  air
  ```

## Next Steps

After setting up the basic authentication:

1. ✅ Test user registration
2. ✅ Test user login
3. ✅ Test protected routes
4. ✅ Test logout functionality
5. 📝 Implement booking system
6. 📝 Add destination management
7. 📝 Integrate payment gateway
8. 📝 Add email notifications

## Additional Resources

- [Next.js Documentation](https://nextjs.org/docs)
- [Go Gin Documentation](https://gin-gonic.com/docs/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)
- [Project Architecture](./ARCHITECTURE.md)
- [API Documentation](./API_DOCUMENTATION.md)

## Support

If you encounter any issues not covered in this guide, please:

1. Check the [Troubleshooting](#troubleshooting) section
2. Review the logs for error messages
3. Consult the project documentation
4. Open an issue on GitHub

---

**Made with Bob**