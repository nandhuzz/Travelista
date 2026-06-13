# Travelista - Third-Party Integrations Guide

## Overview

This document outlines all third-party service integrations, implementation details, and best practices for the Travelista platform.

## Integration Architecture

```mermaid
graph TB
    subgraph "Travelista Platform"
        API[API Server]
        Frontend[Frontend Apps]
    end
    
    subgraph "Payment Services"
        Razorpay[Razorpay]
        Stripe[Stripe]
    end
    
    subgraph "Communication Services"
        SendGrid[SendGrid Email]
        Twilio[Twilio SMS]
        FCM[Firebase Cloud Messaging]
    end
    
    subgraph "Maps & Location"
        GoogleMaps[Google Maps API]
        Mapbox[Mapbox GL JS]
    end
    
    subgraph "Storage & CDN"
        S3[AWS S3]
        CloudFront[CloudFront CDN]
        R2[Cloudflare R2]
    end
    
    subgraph "Authentication"
        GoogleOAuth[Google OAuth]
        AppleID[Apple Sign In]
    end
    
    subgraph "Monitoring & Analytics"
        Sentry[Sentry]
        PostHog[PostHog]
        GA[Google Analytics]
    end
    
    subgraph "Other Services"
        Weather[OpenWeatherMap]
        Currency[Exchange Rate API]
    end
    
    API --> Razorpay
    API --> Stripe
    API --> SendGrid
    API --> Twilio
    API --> FCM
    API --> S3
    API --> GoogleOAuth
    API --> AppleID
    API --> Sentry
    API --> Weather
    API --> Currency
    
    Frontend --> GoogleMaps
    Frontend --> Mapbox
    Frontend --> CloudFront
    Frontend --> PostHog
    Frontend --> GA
```

## Payment Integrations

### Razorpay (Primary - India)

#### Setup
```bash
# Install SDK
go get github.com/razorpay/razorpay-go
```

#### Configuration
```go
// apps/api/internal/services/payment/razorpay.go
import (
    razorpay "github.com/razorpay/razorpay-go"
)

type RazorpayService struct {
    client *razorpay.Client
}

func NewRazorpayService() *RazorpayService {
    client := razorpay.NewClient(
        os.Getenv("RAZORPAY_KEY_ID"),
        os.Getenv("RAZORPAY_KEY_SECRET"),
    )
    
    return &RazorpayService{client: client}
}
```

#### Create Order
```go
func (s *RazorpayService) CreateOrder(amount int, currency string, receipt string) (*razorpay.Order, error) {
    data := map[string]interface{}{
        "amount":   amount * 100, // Amount in paise
        "currency": currency,
        "receipt":  receipt,
        "notes": map[string]interface{}{
            "platform": "travelista",
        },
    }
    
    order, err := s.client.Order.Create(data, nil)
    if err != nil {
        return nil, err
    }
    
    return order, nil
}
```

#### Verify Payment
```go
func (s *RazorpayService) VerifyPayment(orderID, paymentID, signature string) bool {
    params := map[string]interface{}{
        "razorpay_order_id":   orderID,
        "razorpay_payment_id": paymentID,
        "razorpay_signature":  signature,
    }
    
    err := s.client.Payment.VerifySignature(params)
    return err == nil
}
```

#### Webhook Handler
```go
func RazorpayWebhook(c *gin.Context) {
    // Verify webhook signature
    signature := c.GetHeader("X-Razorpay-Signature")
    body, _ := c.GetRawData()
    
    if !verifyWebhookSignature(body, signature) {
        c.JSON(400, gin.H{"error": "Invalid signature"})
        return
    }
    
    var event RazorpayEvent
    json.Unmarshal(body, &event)
    
    switch event.Event {
    case "payment.captured":
        handlePaymentCaptured(event.Payload)
    case "payment.failed":
        handlePaymentFailed(event.Payload)
    case "refund.processed":
        handleRefundProcessed(event.Payload)
    }
    
    c.JSON(200, gin.H{"status": "ok"})
}
```

#### Refund Processing
```go
func (s *RazorpayService) CreateRefund(paymentID string, amount int) (*razorpay.Refund, error) {
    data := map[string]interface{}{
        "amount": amount * 100,
        "notes": map[string]interface{}{
            "reason": "Customer cancellation",
        },
    }
    
    refund, err := s.client.Payment.Refund(paymentID, data, nil)
    if err != nil {
        return nil, err
    }
    
    return refund, nil
}
```

### Stripe (International)

#### Setup
```bash
# Install SDK
go get github.com/stripe/stripe-go/v76
```

#### Configuration
```go
import (
    "github.com/stripe/stripe-go/v76"
    "github.com/stripe/stripe-go/v76/paymentintent"
)

func init() {
    stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
}
```

#### Create Payment Intent
```go
func CreatePaymentIntent(amount int64, currency string) (*stripe.PaymentIntent, error) {
    params := &stripe.PaymentIntentParams{
        Amount:   stripe.Int64(amount),
        Currency: stripe.String(currency),
        AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
            Enabled: stripe.Bool(true),
        },
    }
    
    pi, err := paymentintent.New(params)
    return pi, err
}
```

#### Webhook Handler
```go
func StripeWebhook(c *gin.Context) {
    payload, _ := c.GetRawData()
    signature := c.GetHeader("Stripe-Signature")
    
    event, err := webhook.ConstructEvent(
        payload,
        signature,
        os.Getenv("STRIPE_WEBHOOK_SECRET"),
    )
    
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid signature"})
        return
    }
    
    switch event.Type {
    case "payment_intent.succeeded":
        handlePaymentSuccess(event.Data.Object)
    case "payment_intent.payment_failed":
        handlePaymentFailed(event.Data.Object)
    }
    
    c.JSON(200, gin.H{"status": "ok"})
}
```

## Communication Services

### SendGrid (Email)

#### Setup
```bash
go get github.com/sendgrid/sendgrid-go
```

#### Configuration
```go
import (
    "github.com/sendgrid/sendgrid-go"
    "github.com/sendgrid/sendgrid-go/helpers/mail"
)

type EmailService struct {
    client *sendgrid.Client
}

func NewEmailService() *EmailService {
    return &EmailService{
        client: sendgrid.NewSendClient(os.Getenv("SENDGRID_API_KEY")),
    }
}
```

#### Send Email
```go
func (s *EmailService) SendEmail(to, subject, htmlContent string) error {
    from := mail.NewEmail("Travelista", os.Getenv("FROM_EMAIL"))
    toEmail := mail.NewEmail("", to)
    message := mail.NewSingleEmail(from, subject, toEmail, "", htmlContent)
    
    response, err := s.client.Send(message)
    if err != nil {
        return err
    }
    
    if response.StatusCode >= 400 {
        return fmt.Errorf("email send failed: %d", response.StatusCode)
    }
    
    return nil
}
```

#### Email Templates
```go
func (s *EmailService) SendBookingConfirmation(booking *Booking) error {
    template := `
    <!DOCTYPE html>
    <html>
    <body>
        <h1>Booking Confirmed!</h1>
        <p>Dear {{.UserName}},</p>
        <p>Your booking {{.BookingNumber}} has been confirmed.</p>
        <p>Travel Date: {{.TravelDate}}</p>
        <p>Package: {{.PackageName}}</p>
        <a href="{{.BookingURL}}">View Booking Details</a>
    </body>
    </html>
    `
    
    data := map[string]interface{}{
        "UserName":      booking.User.FirstName,
        "BookingNumber": booking.BookingNumber,
        "TravelDate":    booking.TravelStartDate,
        "PackageName":   booking.Package.Title,
        "BookingURL":    fmt.Sprintf("https://travelista.com/bookings/%s", booking.ID),
    }
    
    htmlContent := renderTemplate(template, data)
    return s.SendEmail(booking.User.Email, "Booking Confirmed", htmlContent)
}
```

### Twilio (SMS)

#### Setup
```bash
go get github.com/twilio/twilio-go
```

#### Configuration
```go
import (
    "github.com/twilio/twilio-go"
    twilioApi "github.com/twilio/twilio-go/rest/api/v2010"
)

type SMSService struct {
    client *twilio.RestClient
}

func NewSMSService() *SMSService {
    return &SMSService{
        client: twilio.NewRestClientWithParams(twilio.ClientParams{
            Username: os.Getenv("TWILIO_ACCOUNT_SID"),
            Password: os.Getenv("TWILIO_AUTH_TOKEN"),
        }),
    }
}
```

#### Send SMS
```go
func (s *SMSService) SendSMS(to, message string) error {
    params := &twilioApi.CreateMessageParams{}
    params.SetTo(to)
    params.SetFrom(os.Getenv("TWILIO_PHONE_NUMBER"))
    params.SetBody(message)
    
    _, err := s.client.Api.CreateMessage(params)
    return err
}
```

### Firebase Cloud Messaging (Push Notifications)

#### Setup
```bash
go get firebase.google.com/go/v4
```

#### Configuration
```go
import (
    firebase "firebase.google.com/go/v4"
    "firebase.google.com/go/v4/messaging"
)

type PushService struct {
    client *messaging.Client
}

func NewPushService() (*PushService, error) {
    app, err := firebase.NewApp(context.Background(), nil)
    if err != nil {
        return nil, err
    }
    
    client, err := app.Messaging(context.Background())
    if err != nil {
        return nil, err
    }
    
    return &PushService{client: client}, nil
}
```

#### Send Push Notification
```go
func (s *PushService) SendNotification(token, title, body string, data map[string]string) error {
    message := &messaging.Message{
        Token: token,
        Notification: &messaging.Notification{
            Title: title,
            Body:  body,
        },
        Data: data,
        Android: &messaging.AndroidConfig{
            Priority: "high",
        },
        APNS: &messaging.APNSConfig{
            Payload: &messaging.APNSPayload{
                Aps: &messaging.Aps{
                    Sound: "default",
                },
            },
        },
    }
    
    _, err := s.client.Send(context.Background(), message)
    return err
}
```

## Maps & Location Services

### Google Maps API

#### Frontend Integration
```typescript
// apps/web/src/lib/maps.ts
import { Loader } from '@googlemaps/js-api-loader';

const loader = new Loader({
  apiKey: process.env.NEXT_PUBLIC_GOOGLE_MAPS_KEY!,
  version: 'weekly',
  libraries: ['places', 'geometry'],
});

export async function initMap(element: HTMLElement, center: google.maps.LatLngLiteral) {
  const { Map } = await loader.importLibrary('maps');
  
  return new Map(element, {
    center,
    zoom: 12,
    mapTypeControl: false,
    streetViewControl: false,
  });
}

export async function searchPlaces(query: string) {
  const { PlacesService } = await loader.importLibrary('places');
  const service = new PlacesService(document.createElement('div'));
  
  return new Promise((resolve, reject) => {
    service.textSearch({ query }, (results, status) => {
      if (status === google.maps.places.PlacesServiceStatus.OK) {
        resolve(results);
      } else {
        reject(status);
      }
    });
  });
}
```

### Mapbox GL JS

#### Frontend Integration
```typescript
// apps/web/src/lib/mapbox.ts
import mapboxgl from 'mapbox-gl';
import 'mapbox-gl/dist/mapbox-gl.css';

mapboxgl.accessToken = process.env.NEXT_PUBLIC_MAPBOX_TOKEN!;

export function createMap(container: string, center: [number, number]) {
  return new mapboxgl.Map({
    container,
    style: 'mapbox://styles/mapbox/streets-v12',
    center,
    zoom: 12,
  });
}

export function addMarker(map: mapboxgl.Map, coordinates: [number, number], popup?: string) {
  const marker = new mapboxgl.Marker()
    .setLngLat(coordinates)
    .addTo(map);
    
  if (popup) {
    marker.setPopup(new mapboxgl.Popup().setHTML(popup));
  }
  
  return marker;
}

export function drawRoute(map: mapboxgl.Map, coordinates: [number, number][]) {
  map.addSource('route', {
    type: 'geojson',
    data: {
      type: 'Feature',
      properties: {},
      geometry: {
        type: 'LineString',
        coordinates,
      },
    },
  });
  
  map.addLayer({
    id: 'route',
    type: 'line',
    source: 'route',
    layout: {
      'line-join': 'round',
      'line-cap': 'round',
    },
    paint: {
      'line-color': '#3b82f6',
      'line-width': 4,
    },
  });
}
```

## Storage & CDN

### AWS S3

#### Setup
```bash
go get github.com/aws/aws-sdk-go/aws
go get github.com/aws/aws-sdk-go/service/s3
```

#### Configuration
```go
import (
    "github.com/aws/aws-sdk-go/aws"
    "github.com/aws/aws-sdk-go/aws/session"
    "github.com/aws/aws-sdk-go/service/s3"
)

type StorageService struct {
    s3Client *s3.S3
    bucket   string
}

func NewStorageService() *StorageService {
    sess := session.Must(session.NewSession(&aws.Config{
        Region: aws.String(os.Getenv("AWS_REGION")),
    }))
    
    return &StorageService{
        s3Client: s3.New(sess),
        bucket:   os.Getenv("S3_BUCKET"),
    }
}
```

#### Upload File
```go
func (s *StorageService) UploadFile(file io.Reader, filename string, contentType string) (string, error) {
    _, err := s.s3Client.PutObject(&s3.PutObjectInput{
        Bucket:      aws.String(s.bucket),
        Key:         aws.String(filename),
        Body:        file,
        ContentType: aws.String(contentType),
        ACL:         aws.String("public-read"),
    })
    
    if err != nil {
        return "", err
    }
    
    url := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s",
        s.bucket,
        os.Getenv("AWS_REGION"),
        filename,
    )
    
    return url, nil
}
```

#### Generate Presigned URL
```go
func (s *StorageService) GetPresignedURL(filename string, expiry time.Duration) (string, error) {
    req, _ := s.s3Client.GetObjectRequest(&s3.GetObjectInput{
        Bucket: aws.String(s.bucket),
        Key:    aws.String(filename),
    })
    
    url, err := req.Presign(expiry)
    return url, err
}
```

## Authentication Services

### Google OAuth

#### Backend Configuration
```go
import "golang.org/x/oauth2/google"

var googleOAuthConfig = &oauth2.Config{
    ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
    ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
    RedirectURL:  "https://api.travelista.com/auth/google/callback",
    Scopes: []string{
        "https://www.googleapis.com/auth/userinfo.email",
        "https://www.googleapis.com/auth/userinfo.profile",
    },
    Endpoint: google.Endpoint,
}
```

#### Frontend Integration
```typescript
// apps/web/src/lib/auth.ts
import { GoogleOAuthProvider, useGoogleLogin } from '@react-oauth/google';

export function GoogleLoginButton() {
  const login = useGoogleLogin({
    onSuccess: async (response) => {
      // Send token to backend
      const result = await fetch('/api/auth/google', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ token: response.access_token }),
      });
      
      const data = await result.json();
      // Store JWT token
      localStorage.setItem('token', data.token);
    },
  });
  
  return <button onClick={() => login()}>Sign in with Google</button>;
}
```

## Monitoring & Analytics

### Sentry (Error Tracking)

#### Backend Setup
```go
import "github.com/getsentry/sentry-go"

func InitSentry() {
    sentry.Init(sentry.ClientOptions{
        Dsn:         os.Getenv("SENTRY_DSN"),
        Environment: os.Getenv("ENV"),
        Release:     os.Getenv("VERSION"),
        TracesSampleRate: 1.0,
    })
}

func CaptureError(err error, context map[string]interface{}) {
    sentry.WithScope(func(scope *sentry.Scope) {
        for key, value := range context {
            scope.SetExtra(key, value)
        }
        sentry.CaptureException(err)
    })
}
```

#### Frontend Setup
```typescript
// apps/web/src/lib/sentry.ts
import * as Sentry from '@sentry/nextjs';

Sentry.init({
  dsn: process.env.NEXT_PUBLIC_SENTRY_DSN,
  environment: process.env.NODE_ENV,
  tracesSampleRate: 1.0,
  beforeSend(event) {
    // Filter sensitive data
    if (event.request) {
      delete event.request.cookies;
    }
    return event;
  },
});
```

### PostHog (Product Analytics)

#### Frontend Setup
```typescript
// apps/web/src/lib/posthog.ts
import posthog from 'posthog-js';

export function initPostHog() {
  if (typeof window !== 'undefined') {
    posthog.init(process.env.NEXT_PUBLIC_POSTHOG_KEY!, {
      api_host: 'https://app.posthog.com',
      loaded: (posthog) => {
        if (process.env.NODE_ENV === 'development') {
          posthog.opt_out_capturing();
        }
      },
    });
  }
}

export function trackEvent(event: string, properties?: Record<string, any>) {
  posthog.capture(event, properties);
}
```

## Weather Service

### OpenWeatherMap

#### Backend Integration
```go
type WeatherService struct {
    apiKey string
}

func NewWeatherService() *WeatherService {
    return &WeatherService{
        apiKey: os.Getenv("OPENWEATHER_API_KEY"),
    }
}

func (s *WeatherService) GetWeather(lat, lon float64) (*Weather, error) {
    url := fmt.Sprintf(
        "https://api.openweathermap.org/data/2.5/weather?lat=%f&lon=%f&appid=%s&units=metric",
        lat, lon, s.apiKey,
    )
    
    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var weather Weather
    err = json.NewDecoder(resp.Body).Decode(&weather)
    return &weather, err
}
```

## Currency Exchange

### Exchange Rate API

#### Backend Integration
```go
type CurrencyService struct {
    apiKey string
}

func (s *CurrencyService) GetExchangeRate(from, to string) (float64, error) {
    url := fmt.Sprintf(
        "https://api.exchangerate-api.com/v4/latest/%s",
        from,
    )
    
    resp, err := http.Get(url)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    var result ExchangeRateResponse
    err = json.NewDecoder(resp.Body).Decode(&result)
    if err != nil {
        return 0, err
    }
    
    rate, ok := result.Rates[to]
    if !ok {
        return 0, fmt.Errorf("currency not found")
    }
    
    return rate, nil
}
```

## Integration Best Practices

### Error Handling
```go
func handleIntegrationError(service string, err error) error {
    // Log error
    logrus.WithFields(logrus.Fields{
        "service": service,
        "error":   err.Error(),
    }).Error("Integration error")
    
    // Send to monitoring
    sentry.CaptureException(err)
    
    // Return user-friendly error
    return fmt.Errorf("service temporarily unavailable")
}
```

### Retry Logic
```go
func retryWithBackoff(fn func() error, maxRetries int) error {
    for i := 0; i < maxRetries; i++ {
        err := fn()
        if err == nil {
            return nil
        }
        
        if i < maxRetries-1 {
            backoff := time.Duration(math.Pow(2, float64(i))) * time.Second
            time.Sleep(backoff)
        }
    }
    
    return fmt.Errorf("max retries exceeded")
}
```

### Rate Limiting
```go
type RateLimiter struct {
    limiter *rate.Limiter
}

func NewRateLimiter(requestsPerSecond int) *RateLimiter {
    return &RateLimiter{
        limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond),
    }
}

func (r *RateLimiter) Wait(ctx context.Context) error {
    return r.limiter.Wait(ctx)
}
```

### Caching
```go
func getCachedOrFetch(key string, fetchFn func() (interface{}, error)) (interface{}, error) {
    // Try cache first
    cached, err := redisClient.Get(ctx, key).Result()
    if err == nil {
        var result interface{}
        json.Unmarshal([]byte(cached), &result)
        return result, nil
    }
    
    // Fetch from service
    result, err := fetchFn()
    if err != nil {
        return nil, err
    }
    
    // Cache result
    data, _ := json.Marshal(result)
    redisClient.Set(ctx, key, data, 5*time.Minute)
    
    return result, nil
}
```

## Cost Optimization

### Service Usage Monitoring
- Track API calls per service
- Set up billing alerts
- Implement usage quotas
- Use caching to reduce calls
- Batch requests where possible

### Free Tier Limits
- **SendGrid**: 100 emails/day
- **Twilio**: Trial credits
- **Google Maps**: $200/month credit
- **Mapbox**: 50,000 requests/month
- **Sentry**: 5,000 events/month
- **PostHog**: 1M events/month

---

**Document Version**: 1.0  
**Last Updated**: 2026-06-13  
**Maintained By**: Integration Team