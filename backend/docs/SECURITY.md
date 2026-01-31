# Security Configuration Guide

This document describes security measures implemented in DownSum and how to properly configure them for production deployment.

## Table of Contents

- [Overview](#overview)
- [Authentication & Authorization](#authentication--authorization)
- [JWT Configuration](#jwt-configuration)
- [Admin Access](#admin-access)
- [CORS Configuration](#cors-configuration)
- [Rate Limiting](#rate-limiting)
- [Production Checklist](#production-checklist)

## Overview

DownSum implements multiple layers of security:

1. **Authentication**: Google OAuth2 with JWT tokens
2. **Authorization**: Role-based access control (RBAC)
3. **Rate Limiting**: Per-user, multi-window rate limiting
4. **CORS**: Environment-aware origin validation
5. **Input Validation**: Request sanitization and validation

## Authentication & Authorization

### OAuth2 Flow

1. User initiates login via `/auth/google`
2. Google OAuth2 callback handled at `/auth/callback`
3. JWT access token (15min) and refresh token (7 days) issued
4. Tokens stored in HttpOnly Secure cookies

### Token Security

| Cookie | HttpOnly | Secure | SameSite | Max-Age |
|--------|----------|--------|----------|---------|
| `access_token` | Yes | Yes | Strict | 15min |
| `refresh_token` | Yes | Yes | Strict | 7 days |

**Important**: Refresh tokens are encrypted before database storage.

## JWT Configuration

### Secret Requirements

JWT secrets must meet these requirements:

| Requirement | Development | Production |
|-------------|-------------|------------|
| Minimum length | 32 characters | 32 characters |
| Character classes | No requirement | 3+ classes (upper, lower, digit, special) |
| Unique characters | No requirement | 12+ unique characters |
| Weak patterns | Allowed | Blocked |

### Environment Variables

```bash
# Required - JWT signing secret (min 32 characters)
JWT_SECRET="your-secure-jwt-secret-at-least-32-chars-long"

# Required - Refresh token encryption secret
REFRESH_TOKEN_SECRET="your-refresh-token-encryption-secret"
```

### Generating Secure Secrets

```bash
# Generate a secure 64-character secret
openssl rand -base64 48

# Or use /dev/urandom
head -c 48 /dev/urandom | base64
```

### Blocked Weak Secrets (Production)

These patterns are rejected in production:
- `secret`, `password`, `changeme`
- `your-secret-key`, `jwt-secret`
- Repetitive patterns (e.g., `secretsecret`)

## Admin Access

### Configuration

Admin endpoints require explicit configuration via environment variables:

```bash
# Required for admin access
ADMIN_USERNAME="your-admin-username"
ADMIN_PASSWORD="your-secure-admin-password"
```

### Security Behavior

| Environment | Credentials Set | Behavior |
|-------------|-----------------|----------|
| Development | No | Access denied (403 Forbidden) |
| Development | Yes | HTTP Basic Auth required |
| Production | No | Access denied (403 Forbidden) |
| Production | Yes | HTTP Basic Auth required |

**Important**: There are NO default credentials. Admin access is disabled until explicitly configured.

### Best Practices

1. Use strong, unique passwords (20+ characters)
2. Rotate admin credentials regularly
3. Use different credentials per environment
4. Monitor failed authentication attempts

## CORS Configuration

### Environment-Aware Defaults

| Environment | Allowed Origins | Wildcard | Localhost Bypass |
|-------------|-----------------|----------|------------------|
| Development | Explicit localhost ports | No | Yes |
| Production | Must be configured | No | No |

### Development Defaults

```yaml
# Auto-allowed in development
- http://localhost:3000
- http://localhost:5173
- http://localhost:8080
- http://127.0.0.1:3000
- http://127.0.0.1:5173
- http://127.0.0.1:8080
```

### Production Configuration

In production, you MUST explicitly configure allowed origins:

```yaml
# config/prod.yaml
cors:
  allowed_origins:
    - "https://yourdomain.com"
    - "https://app.yourdomain.com"
```

### Security Features

- **No wildcard (`*`) in production**: Automatically filtered out
- **Origin validation**: Each request's origin checked against whitelist
- **Logging**: Rejected CORS requests are logged with origin details
- **Security headers**: HSTS, X-Content-Type-Options, X-Frame-Options added

### SSE Endpoints

Server-Sent Events endpoints (`/stream/*`) have their own CORS validation:

```go
// Configure allowed origins for SSE
sseHandler := handler.NewSSEHandlerWithOrigins(
    ragSvc,
    logger,
    []string{"https://yourdomain.com"},
)
```

## Rate Limiting

See [RATE_LIMITING.md](./RATE_LIMITING.md) for comprehensive rate limiting documentation.

### Quick Overview

| Tier | API/min | AI Generation/day | Deep Summary/day |
|------|---------|-------------------|------------------|
| Free | 30 | 50 | 20 |
| Basic | 100 | 1,000 | 100 |
| Pro | 300 | 5,000 | 500 |
| Enterprise | 1,000 | 20,000 | 2,000 |

## Production Checklist

Before deploying to production, verify:

### Required Environment Variables

- [ ] `APP_ENV=production` or `APP_ENV=PROD`
- [ ] `JWT_SECRET` (32+ chars, high entropy)
- [ ] `REFRESH_TOKEN_SECRET` (32+ chars)
- [ ] `ADMIN_USERNAME` (if admin access needed)
- [ ] `ADMIN_PASSWORD` (if admin access needed)
- [ ] `GOOGLE_CLIENT_ID`
- [ ] `GOOGLE_CLIENT_SECRET`
- [ ] `GOOGLE_REDIRECT_URL`

### Configuration

- [ ] CORS origins explicitly configured (no wildcards)
- [ ] Rate limits appropriate for expected traffic
- [ ] HTTPS enforced (cookies have Secure flag)
- [ ] Logging configured (no sensitive data)

### Security Headers

Automatically set by CORS middleware:
- `Strict-Transport-Security: max-age=31536000; includeSubDomains`
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`

### Monitoring

- [ ] Failed auth attempts logged and monitored
- [ ] Rate limit hits tracked
- [ ] CORS rejections monitored
- [ ] Error rates dashboarded

## Incident Response

### Compromised JWT Secret

1. Generate new secret immediately
2. Restart all application instances
3. All existing tokens become invalid
4. Users will need to re-authenticate

### Compromised Admin Credentials

1. Change credentials immediately
2. Review admin action logs
3. Check for unauthorized changes
4. Rotate any secrets admin had access to

### Rate Limit Abuse

1. Identify source (user ID or IP)
2. Consider temporary ban via blocked origins
3. Review if limits need adjustment
4. Check for bot patterns

## Security Updates

Stay updated on security patches:

1. Monitor Go security advisories
2. Run `go mod tidy` and update dependencies regularly
3. Use `govulncheck` for vulnerability scanning:
   ```bash
   go install golang.org/x/vuln/cmd/govulncheck@latest
   govulncheck ./...
   ```

## Reporting Security Issues

If you discover a security vulnerability, please report it responsibly:

1. Do NOT open a public issue
2. Email security concerns to the maintainers
3. Include detailed reproduction steps
4. Allow time for fix before disclosure
