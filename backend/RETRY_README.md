# Retry System for DownSum

This document describes the system for handling network errors and timeouts when downloading subtitles.

## Problem

The system may encounter network errors when downloading subtitles:
```
Read timed out
Connection refused
Network is unreachable
```

## Solution

### Go client with built-in retry logic

#### Core methods:

##### `GetSubtitleGoOutputWithRetry`
```go
func (s *SubtitleContentService) GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error)
```

- Uses the built-in Go downsub client
- Automatically retries on network errors
- Increases the delay between attempts (30s, 60s, 90s)
- Logs all attempts and results

##### `shouldRetryError`
```go
func (s *SubtitleContentService) shouldRetryError(err error) bool
```

Determines which errors should be retried:
- `Read timed out`
- `timeout`
- `connection refused`
- `network is unreachable`
- `no route to host`
- `connection reset`
- `broken pipe`
- `context deadline exceeded`

### 2. Updated Worker

The worker uses `GetSubtitleGoOutputWithRetry` for reliable downloads:

```go
// Fetch pyOut with retries for network errors
pyOut, err := h.subtitleSvc.GetSubtitleGoOutputWithRetry(ctx, videoID, 3)
```

## Configuration

### dev.yaml
```yaml
# YouTube settings
youtube:
  max_retries: 3
  base_timeout: 30
  retry_backoff: 30
```

## Testing

### Running Go service tests:
```bash
cd backend && go test ./internal/service -v -run TestGetSubtitleGoOutputWithRetry
```

### Tests cover:
1. **Base case**: Working with a valid video ID
2. **Retries**: Automatic recovery after network errors
3. **Error handling**: Correct handling of invalid data

## Monitoring

### Go service logs:
```
INFO    retrying pyOut fetch (downsub)    {"videoID": "7Oi5h2RNa0Q", "attempt": 1, "error": "Read timed out"}
INFO    pyOut successfully fetched after retry (downsub)    {"videoID": "7Oi5h2RNa0Q", "attempts": 2}
```

## Benefits

1. **Reliability**: Automatic recovery after temporary network issues
2. **Monitoring**: Detailed logging of all attempts
3. **Flexibility**: Configurable number of attempts and delays
4. **Native implementation**: Pure Go, no external dependencies
5. **Smart logic**: Only network errors are retried, not logic errors

## Usage

### Recommended approach:
Always use `GetSubtitleGoOutputWithRetry` instead of `GetSubtitleGoOutput` for better reliability:

```go
pyOut, err := subtitleSvc.GetSubtitleGoOutputWithRetry(ctx, videoID, 3)
if err != nil {
    return fmt.Errorf("failed to fetch subtitle: %w", err)
}
```
