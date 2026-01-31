# Rate Limiting System

DownSum implements a comprehensive, production-grade rate limiting system designed to prevent abuse, ensure fair usage, and respect upstream API provider limits (particularly OpenRouter).

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [User Tiers](#user-tiers)
- [Rate Limit Windows](#rate-limit-windows)
- [Operation-Specific Limits](#operation-specific-limits)
- [OpenRouter Integration](#openrouter-integration)
- [HTTP Headers](#http-headers)
- [Configuration](#configuration)
- [Usage Examples](#usage-examples)
- [Best Practices](#best-practices)

## Overview

The rate limiting system provides:

- **Per-user tracking**: Each authenticated user has individual rate limit counters
- **IP-based fallback**: Unauthenticated requests are limited by IP address
- **Multiple time windows**: Limits enforced per second, minute, hour, and day
- **Tier-based limits**: Different limits for Free, Basic, Pro, and Enterprise users
- **Operation-specific limits**: Different limits for different API operations
- **Burst handling**: Allows temporary spikes above the steady-state rate
- **Graceful degradation**: Returns proper HTTP 429 responses with `Retry-After` headers

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      HTTP Request                            │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│                   Auth Middleware                            │
│  - Extract user_id from JWT                                  │
│  - Determine user_tier from database/context                 │
└─────────────────────────┬───────────────────────────────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────────────┐
│              UserRateLimiter Middleware                      │
│  ┌─────────────────────────────────────────────────────┐    │
│  │  Get or Create UserRateLimitState                   │    │
│  │  - Keyed by user_id (or IP for anonymous)           │    │
│  │  - Contains window counters for all time windows    │    │
│  └─────────────────────────────────────────────────────┘    │
│                          │                                   │
│                          ▼                                   │
│  ┌─────────────────────────────────────────────────────┐    │
│  │  Check All Time Windows                             │    │
│  │  - Per-second limit                                 │    │
│  │  - Per-minute limit                                 │    │
│  │  - Per-hour limit                                   │    │
│  │  - Per-day limit                                    │    │
│  │  - Apply burst multiplier                           │    │
│  └─────────────────────────────────────────────────────┘    │
│                          │                                   │
│            ┌─────────────┴─────────────┐                    │
│            │                           │                     │
│            ▼                           ▼                     │
│     ┌──────────┐               ┌───────────────┐            │
│     │ ALLOWED  │               │   REJECTED    │            │
│     │          │               │               │            │
│     │ Increment│               │ Return 429    │            │
│     │ counters │               │ with headers  │            │
│     └──────────┘               └───────────────┘            │
└─────────────────────────────────────────────────────────────┘
```

## User Tiers

| Tier | Description | Typical Use Case |
|------|-------------|------------------|
| `free` | Default tier for new/anonymous users | Personal experimentation |
| `basic` | Entry-level paid tier | Individual power users |
| `pro` | Professional tier | Small teams, developers |
| `enterprise` | Highest tier | Large organizations |

## Rate Limit Windows

The system enforces limits across multiple time windows simultaneously:

| Window | Duration | Purpose |
|--------|----------|---------|
| `second` | 1s | Prevent rapid-fire requests (burst protection) |
| `minute` | 60s | Standard rate limiting window |
| `hour` | 3600s | Medium-term abuse prevention |
| `day` | 86400s | Long-term quota management |

A request must pass **all** window checks to be allowed. This prevents both:
- Short-term bursts that could overwhelm the system
- Long-term abuse that slowly accumulates

## Operation-Specific Limits

Different API operations have different rate limits based on their cost and impact:

### General API (`api`)

Standard API requests (listing, viewing, status checks).

| Tier | Per Second | Per Minute | Per Hour | Per Day | Burst |
|------|------------|------------|----------|---------|-------|
| Free | 2 | 30 | 300 | 1,000 | 1.5x |
| Basic | 5 | 100 | 1,000 | 5,000 | 2.0x |
| Pro | 10 | 300 | 3,000 | 20,000 | 2.0x |
| Enterprise | 50 | 1,000 | 10,000 | 100,000 | 3.0x |

### AI Generation (`ai_generation`)

AI-powered summary generation (most expensive operation).

| Tier | Per Second | Per Minute | Per Hour | Per Day | Burst |
|------|------------|------------|----------|---------|-------|
| Free | 1 | 10 | 50 | 50 | 1.2x |
| Basic | 1 | 20 | 200 | 1,000 | 1.5x |
| Pro | 2 | 60 | 500 | 5,000 | 2.0x |
| Enterprise | 5 | 200 | 2,000 | 20,000 | 2.0x |

### Subtitle Fetch (`subtitle_fetch`)

Downloading subtitles from YouTube.

| Tier | Per Second | Per Minute | Per Hour | Per Day | Burst |
|------|------------|------------|----------|---------|-------|
| Free | 1 | 5 | 20 | 50 | 1.5x |
| Basic | 2 | 20 | 100 | 500 | 2.0x |
| Pro | 5 | 50 | 300 | 2,000 | 2.0x |
| Enterprise | 10 | 100 | 1,000 | 10,000 | 2.0x |

### Deep Summary (`deep_summary`)

RAG-powered deep analysis (most resource-intensive).

| Tier | Per Second | Per Minute | Per Hour | Per Day | Burst |
|------|------------|------------|----------|---------|-------|
| Free | 0 | 2 | 10 | 20 | 1.0x |
| Basic | 1 | 5 | 30 | 100 | 1.5x |
| Pro | 1 | 15 | 100 | 500 | 2.0x |
| Enterprise | 2 | 30 | 300 | 2,000 | 2.0x |

### Streaming (`streaming`)

Server-Sent Events (SSE) connections.

| Tier | Per Second | Per Minute | Per Hour | Per Day | Burst |
|------|------------|------------|----------|---------|-------|
| Free | 1 | 5 | 20 | 50 | 1.0x |
| Basic | 2 | 10 | 60 | 200 | 1.5x |
| Pro | 3 | 30 | 200 | 1,000 | 2.0x |
| Enterprise | 5 | 60 | 500 | 5,000 | 2.0x |

## OpenRouter Integration

Our rate limits are designed to align with [OpenRouter's API limits](https://openrouter.ai/docs/api/reference/limits):

### OpenRouter Limits (as of 2025)

**Free Model Usage (`:free` suffix models):**

| Condition | Per Minute | Per Day |
|-----------|------------|---------|
| No credits purchased | 20 | 50 |
| $10+ credits purchased | 20 | 1,000 |

**Paid Models:**
- No platform-level limits
- Dynamic RPS: $1 balance = 1 RPS (max 500 RPS)
- Upstream provider limits may apply

### How We Handle OpenRouter Limits

1. **Conservative defaults**: Our Free tier limits (50/day) match OpenRouter's free tier
2. **Buffer zone**: We limit before hitting OpenRouter to prevent 429 cascades
3. **Tier alignment**: Our tiers roughly correspond to OpenRouter credit levels:
   - Free → No credits
   - Basic → $10+ credits
   - Pro → Higher balance ($10-100)
   - Enterprise → High balance ($100+)

### OpenRouter Error Handling

When OpenRouter returns a 429 error:
1. Circuit breaker records the failure
2. Retry logic with exponential backoff kicks in
3. Fallback to alternative provider (if configured)
4. User sees graceful error message

## HTTP Headers

### Request Headers

No special headers required for rate limiting.

### Response Headers

**Standard Headers (RFC 6585 compliant):**

| Header | Description | Example |
|--------|-------------|---------|
| `X-RateLimit-Limit` | Requests allowed per minute | `60` |
| `X-RateLimit-Remaining` | Requests remaining in current window | `45` |
| `X-RateLimit-Reset` | Unix timestamp when the limit resets | `1706745600` |
| `Retry-After` | Seconds to wait before retrying (only on 429) | `30` |

**Extended Headers (per window):**

| Header | Description |
|--------|-------------|
| `X-RateLimit-second-Limit` | Per-second limit |
| `X-RateLimit-second-Remaining` | Remaining per-second requests |
| `X-RateLimit-minute-Limit` | Per-minute limit |
| `X-RateLimit-minute-Remaining` | Remaining per-minute requests |
| `X-RateLimit-hour-Limit` | Per-hour limit |
| `X-RateLimit-hour-Remaining` | Remaining per-hour requests |
| `X-RateLimit-day-Limit` | Per-day limit |
| `X-RateLimit-day-Remaining` | Remaining per-day requests |

### Error Response (429 Too Many Requests)

```json
{
  "error": "rate limit exceeded",
  "retry_after": 30.5,
  "message": "Please retry after 30s"
}
```

## Configuration

### YAML Configuration

```yaml
rate_limit:
  # Cleanup interval for inactive users
  cleanup_interval: 10m

  # Override default limits per operation
  api:
    free:
      per_second: 2
      per_minute: 30
      per_hour: 300
      per_day: 1000
      burst_multiplier: 1.5
    basic:
      per_second: 5
      per_minute: 100
      per_hour: 1000
      per_day: 5000
      burst_multiplier: 2.0
```

### Environment Variables

```bash
# Disable rate limiting (for development only!)
RATE_LIMIT_DISABLED=true

# Override specific limits
RATE_LIMIT_FREE_PER_DAY=100
RATE_LIMIT_BASIC_PER_MINUTE=200
```

## Usage Examples

### Go Code Integration

```go
package main

import (
    "github.com/Jacke/downsum/internal/middleware"
    "github.com/go-chi/chi/v5"
    "go.uber.org/zap"
)

func main() {
    logger, _ := zap.NewProduction()

    // Create rate limiter with default limits
    rateLimiter := middleware.NewUserRateLimiter(
        middleware.UserRateLimiterConfig{
            Limits: middleware.DefaultOperationLimits(),
            GetUserID: func(r *http.Request) string {
                // Get from JWT claims
                if userID, ok := r.Context().Value("user_id").(string); ok {
                    return userID
                }
                return r.RemoteAddr
            },
            GetUserTier: func(r *http.Request) middleware.UserTier {
                if tier, ok := r.Context().Value("user_tier").(string); ok {
                    return middleware.UserTier(tier)
                }
                return middleware.TierFree
            },
        },
        logger,
    )
    defer rateLimiter.Stop()

    r := chi.NewRouter()

    // Apply to specific routes
    r.Route("/api/v1", func(r chi.Router) {
        // General API rate limit
        r.Use(rateLimiter.Middleware("api"))

        r.Route("/summaries", func(r chi.Router) {
            // More restrictive limit for AI operations
            r.Use(rateLimiter.Middleware("ai_generation"))
            r.Post("/generate", handleGenerate)
        })

        r.Route("/rag", func(r chi.Router) {
            // Even more restrictive for deep summaries
            r.Use(rateLimiter.Middleware("deep_summary"))
            r.Post("/summaries/deep", handleDeepSummary)
        })
    })
}
```

### OpenRouter-Specific Limiter

```go
// For routes that call OpenRouter directly
openRouterLimiter := middleware.NewOpenRouterLimiter(
    logger,
    getUserIDFunc,
    getUserTierFunc,
)
defer openRouterLimiter.Stop()

r.Route("/api/v1/ai", func(r chi.Router) {
    r.Use(openRouterLimiter.Middleware("api"))
    // ... routes
})
```

### Checking User Stats

```go
// Get current rate limit stats for a user
stats := rateLimiter.GetUserStats("user-123")
fmt.Printf("User stats: %+v\n", stats)
// Output: map[user_id:user-123 tier:basic last_access:2025-01-31T10:00:00Z windows:map[minute:map[count:5 window_end:2025-01-31T10:01:00Z]]]
```

## Best Practices

### For API Consumers

1. **Check headers**: Always check `X-RateLimit-Remaining` before making requests
2. **Implement backoff**: On 429, use the `Retry-After` header
3. **Batch requests**: Combine multiple operations when possible
4. **Cache responses**: Don't re-fetch data that hasn't changed
5. **Use webhooks**: For async operations, use webhooks instead of polling

### For Developers

1. **Test limits**: Use lower limits in development to catch issues early
2. **Monitor usage**: Track rate limit hits in metrics
3. **Graceful handling**: Show users meaningful error messages
4. **Tier upgrades**: Prompt users to upgrade when hitting limits frequently

### Client-Side Implementation

```typescript
// TypeScript example for handling rate limits
async function fetchWithRateLimit(url: string, options?: RequestInit): Promise<Response> {
  const response = await fetch(url, options);

  // Store rate limit info
  const remaining = parseInt(response.headers.get('X-RateLimit-Remaining') || '0');
  const resetTime = parseInt(response.headers.get('X-RateLimit-Reset') || '0');

  if (response.status === 429) {
    const retryAfter = parseInt(response.headers.get('Retry-After') || '60');
    console.warn(`Rate limited. Retry after ${retryAfter}s`);

    // Wait and retry
    await new Promise(resolve => setTimeout(resolve, retryAfter * 1000));
    return fetchWithRateLimit(url, options);
  }

  // Proactive slowdown when running low
  if (remaining < 5) {
    console.warn(`Only ${remaining} requests remaining until ${new Date(resetTime * 1000)}`);
  }

  return response;
}
```

## Monitoring & Alerting

### Metrics to Track

- `rate_limit_exceeded_total` - Counter of 429 responses by user/tier/operation
- `rate_limit_remaining_gauge` - Current remaining requests per user
- `rate_limit_utilization_ratio` - Percentage of limit used

### Alerting Thresholds

| Metric | Warning | Critical |
|--------|---------|----------|
| 429 rate per minute | >10 | >100 |
| Average utilization | >70% | >90% |
| Users hitting daily limit | >5% | >20% |

## Troubleshooting

### Common Issues

**"I'm getting 429 but I haven't made many requests"**
- Check if you're sharing an IP with other users (corporate network)
- Verify your authentication token is being sent correctly
- Check the daily limit, not just minute limits

**"Rate limits seem inconsistent"**
- Different endpoints have different limits
- Burst multiplier allows temporary spikes
- Window boundaries can cause apparent inconsistency

**"My Enterprise tier still has limits"**
- All tiers have limits to prevent abuse
- Contact support for custom limits
- Check if upstream providers (OpenRouter) are limiting

## References

- [OpenRouter Rate Limits Documentation](https://openrouter.ai/docs/api/reference/limits)
- [OpenRouter FAQ](https://openrouter.ai/docs/faq)
- [RFC 6585 - Additional HTTP Status Codes](https://tools.ietf.org/html/rfc6585)
- [IETF Rate Limiting Headers Draft](https://datatracker.ietf.org/doc/html/draft-ietf-httpapi-ratelimit-headers)
