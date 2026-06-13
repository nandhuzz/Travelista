# Travelista - Testing Strategy

## Overview

This document outlines the comprehensive testing strategy for the Travelista platform, covering all layers from unit tests to end-to-end tests.

## Testing Pyramid

```mermaid
graph TB
    subgraph "Testing Pyramid"
        E2E[End-to-End Tests<br/>10%]
        Integration[Integration Tests<br/>30%]
        Unit[Unit Tests<br/>60%]
    end
    
    Unit --> Integration
    Integration --> E2E
    
    style E2E fill:#ff6b6b
    style Integration fill:#ffd93d
    style Unit fill:#6bcf7f
```

## Testing Principles

1. **Test Early, Test Often**: Write tests alongside code
2. **Fast Feedback**: Unit tests should run in milliseconds
3. **Isolation**: Tests should be independent
4. **Maintainability**: Tests should be easy to understand and maintain
5. **Coverage**: Aim for 80%+ code coverage
6. **Realistic**: Integration tests should use real dependencies when possible

## Frontend Testing

### Unit Tests (Jest + React Testing Library)

#### Setup
```bash
# Install dependencies
pnpm add -D jest @testing-library/react @testing-library/jest-dom @testing-library/user-event
```

#### Configuration
```javascript
// apps/web/jest.config.js
module.exports = {
  testEnvironment: 'jsdom',
  setupFilesAfterEnv: ['<rootDir>/jest.setup.js'],
  moduleNameMapper: {
    '^@/(.*)$': '<rootDir>/src/$1',
    '\\.(css|less|scss|sass)$': 'identity-obj-proxy',
  },
  collectCoverageFrom: [
    'src/**/*.{js,jsx,ts,tsx}',
    '!src/**/*.d.ts',
    '!src/**/*.stories.tsx',
  ],
  coverageThreshold: {
    global: {
      branches: 80,
      functions: 80,
      lines: 80,
      statements: 80,
    },
  },
};
```

#### Component Testing
```typescript
// apps/web/src/components/PackageCard.test.tsx
import { render, screen, fireEvent } from '@testing-library/react';
import { PackageCard } from './PackageCard';

describe('PackageCard', () => {
  const mockPackage = {
    id: '1',
    title: 'Bali Adventure',
    price: 25000,
    rating: 4.8,
    image: '/images/bali.jpg',
  };

  it('renders package information correctly', () => {
    render(<PackageCard package={mockPackage} />);
    
    expect(screen.getByText('Bali Adventure')).toBeInTheDocument();
    expect(screen.getByText('₹25,000')).toBeInTheDocument();
    expect(screen.getByText('4.8')).toBeInTheDocument();
  });

  it('calls onBook when book button is clicked', () => {
    const onBook = jest.fn();
    render(<PackageCard package={mockPackage} onBook={onBook} />);
    
    const bookButton = screen.getByRole('button', { name: /book now/i });
    fireEvent.click(bookButton);
    
    expect(onBook).toHaveBeenCalledWith(mockPackage.id);
  });

  it('displays discount badge when discount is available', () => {
    const discountedPackage = { ...mockPackage, discount: 10 };
    render(<PackageCard package={discountedPackage} />);
    
    expect(screen.getByText('10% OFF')).toBeInTheDocument();
  });
});
```

#### Hook Testing
```typescript
// apps/web/src/hooks/useBooking.test.ts
import { renderHook, act } from '@testing-library/react';
import { useBooking } from './useBooking';

describe('useBooking', () => {
  it('creates booking successfully', async () => {
    const { result } = renderHook(() => useBooking());
    
    await act(async () => {
      await result.current.createBooking({
        packageId: '1',
        travelers: 2,
      });
    });
    
    expect(result.current.booking).toBeDefined();
    expect(result.current.loading).toBe(false);
    expect(result.current.error).toBeNull();
  });

  it('handles booking error', async () => {
    const { result } = renderHook(() => useBooking());
    
    await act(async () => {
      await result.current.createBooking({
        packageId: 'invalid',
        travelers: 0,
      });
    });
    
    expect(result.current.error).toBeDefined();
    expect(result.current.booking).toBeNull();
  });
});
```

#### API Client Testing
```typescript
// apps/web/src/lib/api.test.ts
import { apiClient } from './api';
import { server } from '../mocks/server';
import { rest } from 'msw';

describe('API Client', () => {
  it('fetches packages successfully', async () => {
    const packages = await apiClient.getPackages();
    
    expect(packages).toHaveLength(10);
    expect(packages[0]).toHaveProperty('id');
    expect(packages[0]).toHaveProperty('title');
  });

  it('handles authentication errors', async () => {
    server.use(
      rest.get('/api/v1/packages', (req, res, ctx) => {
        return res(ctx.status(401), ctx.json({ error: 'Unauthorized' }));
      })
    );
    
    await expect(apiClient.getPackages()).rejects.toThrow('Unauthorized');
  });

  it('retries failed requests', async () => {
    let attempts = 0;
    server.use(
      rest.get('/api/v1/packages', (req, res, ctx) => {
        attempts++;
        if (attempts < 3) {
          return res(ctx.status(500));
        }
        return res(ctx.json([]));
      })
    );
    
    const packages = await apiClient.getPackages();
    expect(attempts).toBe(3);
    expect(packages).toEqual([]);
  });
});
```

### Integration Tests

#### Page Testing
```typescript
// apps/web/src/app/packages/[id]/page.test.tsx
import { render, screen, waitFor } from '@testing-library/react';
import PackagePage from './page';
import { server } from '@/mocks/server';
import { rest } from 'msw';

describe('Package Detail Page', () => {
  it('displays package details', async () => {
    render(<PackagePage params={{ id: '1' }} />);
    
    await waitFor(() => {
      expect(screen.getByText('Bali Adventure')).toBeInTheDocument();
    });
    
    expect(screen.getByText(/5 days/i)).toBeInTheDocument();
    expect(screen.getByText(/₹25,000/i)).toBeInTheDocument();
  });

  it('shows loading state', () => {
    render(<PackagePage params={{ id: '1' }} />);
    
    expect(screen.getByTestId('loading-spinner')).toBeInTheDocument();
  });

  it('handles package not found', async () => {
    server.use(
      rest.get('/api/v1/packages/:id', (req, res, ctx) => {
        return res(ctx.status(404), ctx.json({ error: 'Not found' }));
      })
    );
    
    render(<PackagePage params={{ id: 'invalid' }} />);
    
    await waitFor(() => {
      expect(screen.getByText(/package not found/i)).toBeInTheDocument();
    });
  });
});
```

### E2E Tests (Playwright)

#### Setup
```bash
pnpm add -D @playwright/test
```

#### Configuration
```typescript
// apps/web/playwright.config.ts
import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: 'html',
  use: {
    baseURL: 'http://localhost:3000',
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'chromium',
      use: { browserName: 'chromium' },
    },
    {
      name: 'firefox',
      use: { browserName: 'firefox' },
    },
    {
      name: 'webkit',
      use: { browserName: 'webkit' },
    },
  ],
});
```

#### E2E Test Examples
```typescript
// apps/web/e2e/booking-flow.spec.ts
import { test, expect } from '@playwright/test';

test.describe('Booking Flow', () => {
  test('complete booking process', async ({ page }) => {
    // Login
    await page.goto('/login');
    await page.fill('[name="email"]', 'test@example.com');
    await page.fill('[name="password"]', 'password123');
    await page.click('button[type="submit"]');
    
    // Browse packages
    await page.goto('/packages');
    await page.click('text=Bali Adventure');
    
    // Book package
    await expect(page.locator('h1')).toContainText('Bali Adventure');
    await page.click('button:has-text("Book Now")');
    
    // Fill traveler details
    await page.fill('[name="travelers[0].firstName"]', 'John');
    await page.fill('[name="travelers[0].lastName"]', 'Doe');
    await page.fill('[name="travelers[0].email"]', 'john@example.com');
    
    // Proceed to payment
    await page.click('button:has-text("Continue to Payment")');
    
    // Verify booking summary
    await expect(page.locator('.booking-summary')).toBeVisible();
    await expect(page.locator('.total-amount')).toContainText('₹25,000');
    
    // Complete payment (mock)
    await page.click('button:has-text("Pay Now")');
    
    // Verify confirmation
    await expect(page.locator('.booking-confirmation')).toBeVisible();
    await expect(page.locator('.booking-number')).toBeVisible();
  });

  test('validates required fields', async ({ page }) => {
    await page.goto('/packages/1');
    await page.click('button:has-text("Book Now")');
    await page.click('button:has-text("Continue to Payment")');
    
    await expect(page.locator('.error-message')).toContainText('required');
  });
});
```

#### Visual Regression Testing
```typescript
// apps/web/e2e/visual.spec.ts
import { test, expect } from '@playwright/test';

test.describe('Visual Regression', () => {
  test('homepage matches snapshot', async ({ page }) => {
    await page.goto('/');
    await expect(page).toHaveScreenshot('homepage.png');
  });

  test('package card matches snapshot', async ({ page }) => {
    await page.goto('/packages');
    const card = page.locator('.package-card').first();
    await expect(card).toHaveScreenshot('package-card.png');
  });
});
```

## Backend Testing

### Unit Tests (Go)

#### Setup
```bash
go get github.com/stretchr/testify
```

#### Service Testing
```go
// apps/api/internal/services/booking/service_test.go
package booking

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

type MockRepository struct {
    mock.Mock
}

func (m *MockRepository) Create(booking *Booking) error {
    args := m.Called(booking)
    return args.Error(0)
}

func TestCreateBooking(t *testing.T) {
    // Setup
    mockRepo := new(MockRepository)
    service := NewService(mockRepo)
    
    booking := &Booking{
        PackageID: "pkg-1",
        UserID:    "user-1",
        Travelers: 2,
    }
    
    mockRepo.On("Create", booking).Return(nil)
    
    // Execute
    err := service.CreateBooking(booking)
    
    // Assert
    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
}

func TestCreateBooking_ValidationError(t *testing.T) {
    mockRepo := new(MockRepository)
    service := NewService(mockRepo)
    
    booking := &Booking{
        PackageID: "",
        UserID:    "user-1",
        Travelers: 0,
    }
    
    err := service.CreateBooking(booking)
    
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "validation")
}
```

#### Handler Testing
```go
// apps/api/internal/api/handlers/booking_test.go
package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

func TestCreateBookingHandler(t *testing.T) {
    gin.SetMode(gin.TestMode)
    
    // Setup
    router := gin.New()
    handler := NewBookingHandler(mockService)
    router.POST("/bookings", handler.CreateBooking)
    
    // Prepare request
    booking := map[string]interface{}{
        "package_id": "pkg-1",
        "travelers":  2,
    }
    body, _ := json.Marshal(booking)
    
    req := httptest.NewRequest("POST", "/bookings", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer valid-token")
    
    w := httptest.NewRecorder()
    
    // Execute
    router.ServeHTTP(w, req)
    
    // Assert
    assert.Equal(t, http.StatusCreated, w.Code)
    
    var response map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &response)
    assert.True(t, response["success"].(bool))
}

func TestCreateBookingHandler_Unauthorized(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    handler := NewBookingHandler(mockService)
    router.POST("/bookings", handler.CreateBooking)
    
    req := httptest.NewRequest("POST", "/bookings", nil)
    w := httptest.NewRecorder()
    
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusUnauthorized, w.Code)
}
```

### Integration Tests

#### Database Integration Tests
```go
// apps/api/internal/repository/booking_test.go
package repository

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
    dsn := "host=localhost user=test password=test dbname=test_db port=5432"
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    assert.NoError(t, err)
    
    // Run migrations
    db.AutoMigrate(&Booking{})
    
    return db
}

func teardownTestDB(t *testing.T, db *gorm.DB) {
    db.Exec("DROP TABLE bookings")
}

func TestBookingRepository_Create(t *testing.T) {
    db := setupTestDB(t)
    defer teardownTestDB(t, db)
    
    repo := NewBookingRepository(db)
    
    booking := &Booking{
        PackageID: "pkg-1",
        UserID:    "user-1",
        Travelers: 2,
    }
    
    err := repo.Create(booking)
    
    assert.NoError(t, err)
    assert.NotEmpty(t, booking.ID)
}

func TestBookingRepository_FindByID(t *testing.T) {
    db := setupTestDB(t)
    defer teardownTestDB(t, db)
    
    repo := NewBookingRepository(db)
    
    // Create booking
    booking := &Booking{
        PackageID: "pkg-1",
        UserID:    "user-1",
        Travelers: 2,
    }
    repo.Create(booking)
    
    // Find booking
    found, err := repo.FindByID(booking.ID)
    
    assert.NoError(t, err)
    assert.Equal(t, booking.ID, found.ID)
    assert.Equal(t, booking.PackageID, found.PackageID)
}
```

#### API Integration Tests
```go
// apps/api/tests/integration/booking_test.go
package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestBookingAPI_CreateAndRetrieve(t *testing.T) {
    // Setup test server
    server := setupTestServer(t)
    defer server.Close()
    
    // Login to get token
    token := loginTestUser(t, server.URL)
    
    // Create booking
    booking := map[string]interface{}{
        "package_id": "pkg-1",
        "travelers":  2,
    }
    body, _ := json.Marshal(booking)
    
    req, _ := http.NewRequest("POST", server.URL+"/api/v1/bookings", bytes.NewBuffer(body))
    req.Header.Set("Authorization", "Bearer "+token)
    req.Header.Set("Content-Type", "application/json")
    
    resp, err := http.DefaultClient.Do(req)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusCreated, resp.StatusCode)
    
    var createResp map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&createResp)
    bookingID := createResp["data"].(map[string]interface{})["id"].(string)
    
    // Retrieve booking
    req, _ = http.NewRequest("GET", server.URL+"/api/v1/bookings/"+bookingID, nil)
    req.Header.Set("Authorization", "Bearer "+token)
    
    resp, err = http.DefaultClient.Do(req)
    assert.NoError(t, err)
    assert.Equal(t, http.StatusOK, resp.StatusCode)
    
    var getResp map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&getResp)
    assert.Equal(t, bookingID, getResp["data"].(map[string]interface{})["id"])
}
```

### Load Testing (k6)

#### Setup
```bash
# Install k6
brew install k6  # macOS
# or
choco install k6  # Windows
```

#### Load Test Script
```javascript
// apps/api/tests/load/booking.js
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '2m', target: 100 },  // Ramp up to 100 users
    { duration: '5m', target: 100 },  // Stay at 100 users
    { duration: '2m', target: 200 },  // Ramp up to 200 users
    { duration: '5m', target: 200 },  // Stay at 200 users
    { duration: '2m', target: 0 },    // Ramp down to 0 users
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],  // 95% of requests should be below 500ms
    http_req_failed: ['rate<0.01'],    // Error rate should be below 1%
  },
};

const BASE_URL = 'https://api.travelista.com';
const TOKEN = 'your-test-token';

export default function () {
  // List packages
  let res = http.get(`${BASE_URL}/api/v1/packages`, {
    headers: { Authorization: `Bearer ${TOKEN}` },
  });
  
  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 500ms': (r) => r.timings.duration < 500,
  });
  
  sleep(1);
  
  // Get package details
  res = http.get(`${BASE_URL}/api/v1/packages/pkg-1`, {
    headers: { Authorization: `Bearer ${TOKEN}` },
  });
  
  check(res, {
    'status is 200': (r) => r.status === 200,
  });
  
  sleep(1);
}
```

#### Run Load Test
```bash
k6 run apps/api/tests/load/booking.js
```

## Test Coverage

### Frontend Coverage
```bash
# Run tests with coverage
pnpm test --coverage

# View coverage report
open coverage/lcov-report/index.html
```

### Backend Coverage
```bash
# Run tests with coverage
go test -coverprofile=coverage.out ./...

# View coverage report
go tool cover -html=coverage.out
```

## Continuous Integration

### GitHub Actions Workflow
```yaml
# .github/workflows/test.yml
name: Test

on:
  pull_request:
    branches: [main, develop]
  push:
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
        
      - name: Run unit tests
        run: pnpm test --coverage
        
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage/lcov.info
          
  backend-test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: postgres
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
          
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
          
      - name: Run tests
        run: |
          cd apps/api
          go test -v -race -coverprofile=coverage.out ./...
          
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./apps/api/coverage.out
          
  e2e-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      
      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: '18'
          
      - name: Install dependencies
        run: pnpm install
        
      - name: Install Playwright
        run: pnpm exec playwright install --with-deps
        
      - name: Run E2E tests
        run: pnpm --filter web e2e
        
      - name: Upload test results
        if: always()
        uses: actions/upload-artifact@v3
        with:
          name: playwright-report
          path: apps/web/playwright-report/
```

## Test Data Management

### Test Fixtures
```typescript
// apps/web/src/test/fixtures/packages.ts
export const mockPackages = [
  {
    id: '1',
    title: 'Bali Adventure',
    price: 25000,
    rating: 4.8,
    duration: 5,
  },
  {
    id: '2',
    title: 'Kerala Backwaters',
    price: 18000,
    rating: 4.6,
    duration: 4,
  },
];
```

### Database Seeding
```go
// apps/api/tests/seed/seed.go
func SeedTestData(db *gorm.DB) error {
    // Create test users
    users := []User{
        {Email: "test@example.com", Role: "user"},
        {Email: "agent@example.com", Role: "travel_agent"},
        {Email: "admin@example.com", Role: "admin"},
    }
    db.Create(&users)
    
    // Create test packages
    packages := []Package{
        {Title: "Bali Adventure", Price: 25000},
        {Title: "Kerala Backwaters", Price: 18000},
    }
    db.Create(&packages)
    
    return nil
}
```

## Best Practices

### Testing Checklist
- [ ] Write tests before or alongside code (TDD)
- [ ] Test happy paths and edge cases
- [ ] Test error handling
- [ ] Use descriptive test names
- [ ] Keep tests independent
- [ ] Mock external dependencies
- [ ] Maintain test data fixtures
- [ ] Run tests in CI/CD
- [ ] Monitor test coverage
- [ ] Review and refactor tests regularly

### Common Pitfalls to Avoid
- Testing implementation details
- Flaky tests
- Slow tests
- Over-mocking
- Insufficient test coverage
- Not testing error cases
- Ignoring test failures

---

**Document Version**: 1.0  
**Last Updated**: 2026-06-13  
**Maintained By**: QA Team