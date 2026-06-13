
# Travelista - User Flow Documentation

## Overview

This document outlines the complete user flows for all roles in the Travelista platform, including step-by-step interactions and decision points.

## User Roles

1. **Guest/Anonymous User** - Browsing without authentication
2. **Registered User/Traveler** - Authenticated customer
3. **Travel Agent** - Package creator and manager
4. **Driver** - Trip executor
5. **Admin** - Platform administrator

---

## 1. Guest User Flows

### 1.1 Browse Destinations Flow

```mermaid
graph TD
    A[Landing Page] --> B[Browse Destinations]
    B --> C{Filter/Search?}
    C -->|Yes| D[Apply Filters]
    C -->|No| E[View Destination List]
    D --> E
    E --> F[Click Destination]
    F --> G[View Destination Details]
    G --> H[View Available Packages]
    H --> I{Want to Book?}
    I -->|Yes| J[Prompt to Login/Register]
    I -->|No| K[Continue Browsing]
    J --> L[Registration/Login Flow]
```

**Steps:**
1. User lands on homepage
2. Clicks "Destinations" or uses search
3. Applies filters (country, type, budget)
4. Views destination cards with images and ratings
5. Clicks on destination for details
6. Views destination information, gallery, and packages
7. Prompted to register/login to book

### 1.2 Search Packages Flow

```mermaid
graph TD
    A[Homepage] --> B[Search Bar]
    B --> C[Enter Search Query]
    C --> D[View Search Results]
    D --> E{Filter Results?}
    E -->|Yes| F[Apply Filters]
    E -->|No| G[View Package Details]
    F --> G
    G --> H{Add to Wishlist?}
    H -->|Yes| I[Prompt Login]
    H -->|No| J{Book Package?}
    J -->|Yes| I
    J -->|No| K[Continue Browsing]
```

**Steps:**
1. User enters search query (destination, activity, dates)
2. System displays matching packages
3. User applies filters (price, duration, rating, type)
4. Views package cards with key information
5. Clicks package for detailed view
6. Reviews itinerary, inclusions, reviews
7. Prompted to login for booking or wishlist

### 1.3 View Travel Experiences Flow

```mermaid
graph TD
    A[Homepage/Explore] --> B[Travel Experiences Section]
    B --> C[View Experience Feed]
    C --> D[Click Experience]
    D --> E[View Full Experience]
    E --> F{Interact?}
    F -->|Like| G[Prompt Login]
    F -->|Comment| G
    F -->|Share| H[Share Options]
    F -->|Continue| I[View More Experiences]
```

**Steps:**
1. User navigates to Experiences section
2. Views feed of travel stories, photos, videos
3. Clicks on experience for full view
4. Views media, description, location
5. Prompted to login for interactions (like, comment)
6. Can share publicly without login

---

## 2. User Registration & Authentication Flows

### 2.1 Registration Flow

```mermaid
graph TD
    A[Click Register] --> B[Choose Registration Method]
    B --> C{Method?}
    C -->|Email| D[Enter Email & Password]
    C -->|Google| E[Google OAuth]
    C -->|Apple| F[Apple Sign In]
    D --> G[Enter Personal Details]
    G --> H[Accept Terms]
    H --> I[Submit Registration]
    I --> J[Send Verification Email]
    J --> K[Email Sent Confirmation]
    K --> L[User Checks Email]
    L --> M[Click Verification Link]
    M --> N[Email Verified]
    N --> O[Redirect to Dashboard]
    E --> O
    F --> O
```

**Steps:**
1. User clicks "Sign Up" button
2. Chooses registration method (Email/Google/Apple)
3. **Email Path:**
   - Enters email and password
   - Enters first name, last name, phone
   - Accepts terms and conditions
   - Submits form
   - Receives verification email
   - Clicks verification link
   - Email verified, redirected to dashboard
4. **OAuth Path:**
   - Redirected to OAuth provider
   - Grants permissions
   - Auto-registered and logged in
   - Redirected to dashboard

### 2.2 Login Flow

```mermaid
graph TD
    A[Click Login] --> B[Choose Login Method]
    B --> C{Method?}
    C -->|Email| D[Enter Credentials]
    C -->|Google| E[Google OAuth]
    C -->|Apple| F[Apple Sign In]
    D --> G{2FA Enabled?}
    G -->|Yes| H[Enter 2FA Code]
    G -->|No| I[Login Success]
    H --> J{Code Valid?}
    J -->|Yes| I
    J -->|No| K[Error: Invalid Code]
    K --> H
    I --> L[Redirect to Dashboard]
    E --> L
    F --> L
```

**Steps:**
1. User clicks "Login" button
2. Chooses login method
3. Enters email and password (or OAuth)
4. If 2FA enabled, enters verification code
5. System validates credentials
6. Creates session and JWT token
7. Redirects to appropriate dashboard based on role

### 2.3 Password Reset Flow

```mermaid
graph TD
    A[Click Forgot Password] --> B[Enter Email]
    B --> C[Submit Request]
    C --> D[Send Reset Email]
    D --> E[User Checks Email]
    E --> F[Click Reset Link]
    F --> G[Enter New Password]
    G --> H[Confirm Password]
    H --> I[Submit New Password]
    I --> J{Valid?}
    J -->|Yes| K[Password Updated]
    J -->|No| L[Show Error]
    L --> G
    K --> M[Redirect to Login]
```

**Steps:**
1. User clicks "Forgot Password"
2. Enters registered email
3. Receives password reset email
4. Clicks reset link (valid for 1 hour)
5. Enters new password (with strength requirements)
6. Confirms new password
7. Password updated successfully
8. Redirected to login page

---

## 3. Registered User/Traveler Flows

### 3.1 Package Booking Flow

```mermaid
graph TD
    A[Browse Packages] --> B[Select Package]
    B --> C[View Package Details]
    C --> D[Click Book Now]
    D --> E[Select Travel Dates]
    E --> F[Enter Number of Travelers]
    F --> G[Enter Traveler Details]
    G --> H[Review Booking Summary]
    H --> I{Apply Coupon?}
    I -->|Yes| J[Enter Coupon Code]
    I -->|No| K[Proceed to Payment]
    J --> L{Valid Coupon?}
    L -->|Yes| K
    L -->|No| M[Show Error]
    M --> I
    K --> N[Select Payment Method]
    N --> O{Payment Method?}
    O -->|Card| P[Enter Card Details]
    O -->|UPI| Q[Enter UPI ID]
    O -->|Wallet| R[Use Wallet Balance]
    O -->|Net Banking| S[Select Bank]
    P --> T[Process Payment]
    Q --> T
    R --> T
    S --> T
    T --> U{Payment Success?}
    U -->|Yes| V[Booking Confirmed]
    U -->|No| W[Payment Failed]
    W --> X[Retry or Cancel]
    X --> N
    V --> Y[Send Confirmation Email]
    Y --> Z[Redirect to Booking Details]
```

**Detailed Steps:**

1. **Package Selection:**
   - User browses and selects package
   - Views complete package details
   - Reviews itinerary, inclusions, reviews
   - Clicks "Book Now"

2. **Travel Details:**
   - Selects travel start date
   - System calculates end date based on package duration
   - Enters number of travelers (within package limits)
   - Validates availability for selected dates

3. **Traveler Information:**
   - Enters details for each traveler:
     - Full name
     - Date of birth
     - Gender
     - ID type and number
     - Passport details (if international)
     - Emergency contact
   - Can save traveler profiles for future bookings

4. **Booking Review:**
   - Reviews all booking details
   - Views price breakdown:
     - Base price × travelers
     - Taxes and fees
     - Discount (if coupon applied)
     - Final amount
   - Adds special requests (optional)

5. **Coupon Application:**
   - Enters coupon code
   - System validates:
     - Code exists and is active
     - Within validity period
     - Meets minimum booking amount
     - User hasn't exceeded usage limit
   - Applies discount to total

6. **Payment:**
   - Selects payment method
   - Enters payment details
   - System processes payment via gateway
   - Handles 3D Secure authentication if required
   - Creates payment record

7. **Confirmation:**
   - Booking status set to "confirmed"
   - Generates booking number
   - Sends confirmation email with:
     - Booking details
     - Payment receipt
     - Itinerary
     - Agent contact information
   - Sends SMS notification
   - Redirects to booking details page

### 3.2 Trip Planning Flow

```mermaid
graph TD
    A[Dashboard] --> B[Click Trip Planner]
    B --> C[Create New Trip]
    C --> D[Enter Trip Details]
    D --> E[Select Destination]
    E --> F[Set Travel Dates]
    F --> G[Add Activities]
    G --> H[Drag & Drop Itinerary]
    H --> I[Add Accommodation]
    I --> J[Add Transportation]
    J --> K[Set Budget]
    K --> L[Invite Collaborators]
    L --> M[Save Trip Plan]
    M --> N{Convert to Booking?}
    N -->|Yes| O[Find Matching Packages]
    N -->|No| P[Keep as Plan]
    O --> Q[Book Package]
```

**Steps:**
1. User accesses Trip Planner
2. Creates new trip with name and description
3. Selects destination(s)
4. Sets travel dates
5. Adds activities and attractions
6. Arranges itinerary day-by-day (drag & drop)
7. Adds accommodation preferences
8. Adds transportation needs
9. Sets budget for each category
10. Invites friends/family to collaborate
11. Saves trip plan
12. Option to find matching packages or keep as plan

### 3.3 Budget Calculator Flow

```mermaid
graph TD
    A[Trip Planner/Package] --> B[Open Budget Calculator]
    B --> C[Enter Destination]
    C --> D[Set Duration]
    D --> E[Number of People]
    E --> F[Add Accommodation Cost]
    F --> G[Add Transportation Cost]
    G --> H[Add Food & Dining]
    H --> I[Add Activities]
    I --> J[Add Shopping Budget]
    J --> K[Add Miscellaneous]
    K --> L[Calculate Total]
    L --> M[View Breakdown]
    M --> N{Split Cost?}
    N -->|Yes| O[Split Among Travelers]
    N -->|No| P[Save Budget]
    O --> P
    P --> Q[Export Budget]
```

**Steps:**
1. User opens budget calculator
2. Enters destination and duration
3. Specifies number of travelers
4. Adds estimated costs for:
   - Accommodation (per night)
   - Transportation (flights, local transport)
   - Food and dining (per day)
   - Activities and attractions
   - Shopping
   - Miscellaneous expenses
5. System calculates total budget
6. Views breakdown by category
7. Option to split cost among travelers
8. Saves budget to trip plan
9. Can export as PDF

### 3.4 Experience Sharing Flow

```mermaid
graph TD
    A[Dashboard] --> B[Click Share Experience]
    B --> C[Select Experience Type]
    C --> D{Type?}
    D -->|Story| E[Write Story]
    D -->|Photos| F[Upload Photos]
    D -->|Video/Reel| G[Upload Video]
    D -->|Blog| H[Write Blog Post]
    E --> I[Add Title & Description]
    F --> I
    G --> I
    H --> I
    I --> J[Select Destination]
    J --> K[Add Tags]
    K --> L[Upload Media]
    L --> M[Set Visibility]
    M --> N{Visibility?}
    N -->|Public| O[Publish]
    N -->|Private| O
    N -->|Followers Only| O
    O --> P[Experience Published]
    P --> Q[Share on Social Media]
```

**Steps:**
1. User clicks "Share Experience"
2. Selects experience type (story/photos/video/blog)
3. Adds title and content
4. Selects associated destination
5. Adds relevant tags
6. Uploads media files (images/videos)
7. Sets visibility (public/private/followers only)
8. Publishes experience
9. Option to share on external social media
10. Experience appears in feed

### 3.5 Review Submission Flow

```mermaid
graph TD
    A[Completed Booking] --> B[Receive Review Request]
    B --> C[Click Write Review]
    C --> D[Rate Overall Experience]
    D --> E[Rate Package]
    E --> F[Rate Agent]
    F --> G[Rate Driver]
    G --> H[Rate Vehicle]
    H --> I[Write Review Title]
    I --> J[Write Detailed Review]
    J --> K[Add Pros & Cons]
    K --> L[Upload Photos]
    L --> M[Submit Review]
    M --> N[Review Pending Moderation]
    N --> O[Review Approved]
    O --> P[Published on Package Page]
```

**Steps:**
1. After trip completion, user receives review request
2. Clicks "Write Review" from email or dashboard
3. Rates different aspects (1-5 stars):
   - Overall experience
   - Package quality
   - Agent service
   - Driver performance
   - Vehicle condition
4. Writes review title (optional)
5. Writes detailed review
6. Adds pros and cons
7. Uploads photos from trip (optional)
8. Submits review
9. Review goes to moderation queue
10. Once approved, published on package page
11. Agent can respond to review

### 3.6 Wishlist Management Flow

```mermaid
graph TD
    A[Browse Packages] --> B[Click Heart Icon]
    B --> C[Add to Wishlist]
    C --> D[View Wishlist]
    D --> E{Actions?}
    E -->|Book| F[Start Booking Flow]
    E -->|Remove| G[Remove from Wishlist]
    E -->|Share| H[Share Wishlist]
    E -->|Add Notes| I[Add Personal Notes]
    F --> J[Package Booking]
    G --> D
    H --> K[Generate Share Link]
    I --> D
```

**Steps:**
1. User browses packages
2. Clicks heart icon on package card
3. Package added to wishlist
4. Can view all wishlist items from dashboard
5. Can add personal notes to each item
6. Can book directly from wishlist
7. Can remove items
8. Can share wishlist with friends/family

---

## 4. Travel Agent Flows

### 4.1 Agent Registration & Verification Flow

```mermaid
graph TD
    A[Register as Agent] --> B[Enter Personal Details]
    B --> C[Enter Company Details]
    C --> D[Upload Documents]
    D --> E[Enter Bank Details]
    E --> F[Submit Application]
    F --> G[Application Pending]
    G --> H[Admin Reviews]
    H --> I{Approved?}
    I -->|Yes| J[Account Activated]
    I -->|No| K[Rejection Email]
    J --> L[Access Agent Portal]
