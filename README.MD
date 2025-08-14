# Goyujin 🛡️

[![Go Reference](https://pkg.go.dev/badge/github.com/tuempresa/goyujin.svg)](https://pkg.go.dev/github.com/tuempresa/goyujin)
[![Go Report Card](https://goreportcard.com/badge/github.com/tuempresa/goyujin)](https://goreportcard.com/report/github.com/tuempresa/goyujin)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A flexible and performant audit logging package for Go applications with automatic rotation, async writing, and multiple framework integrations.

## Features

- 📝 **Structured JSON logging** with comprehensive audit fields
- 🔄 **Automatic log rotation** by size and age
- ⚡ **Async logging** with configurable buffer size
- 🗜️ **Optional compression** for rotated logs
- 🌍 **Timezone support** for timestamps
- 🔌 **Framework integrations** (Gin, Echo, Chi, standard HTTP)
- 🎯 **Zero dependencies** for core functionality
- 🧵 **Thread-safe** operations
- 📊 **Built-in statistics** and monitoring

## Installation

```bash
go get github.com/tuempresa/goyujin
```

## Quick Start

### Basic Usage

```go
package main

import (
    "context"
    "log"
    "github.com/tuempresa/goyujin"
)

func main() {
    // Create logger with defaults
    logger := goyujin.MustNew()
    defer logger.Close()
    
    // Log an audit entry
    ctx := context.Background()
    logger.Log(ctx, goyujin.Entry{
        UserID:   "user123",
        Action:   "LOGIN",
        Response: 200,
    })
}
```

### With Custom Configuration

```go
logger, err := goyujin.New(
    goyujin.WithLogDir("./audit_logs"),
    goyujin.WithRotation(24*time.Hour),
    goyujin.WithMaxSize(50*1024*1024), // 50MB
    goyujin.WithAsync(1000),
    goyujin.WithTimeZone("America/New_York"),
    goyujin.WithCompression(),
)
if err != nil {
    log.Fatal(err)
}
defer logger.Close()
```

## Framework Integration

### Gin

```go
import (
    "github.com/gin-gonic/gin"
    "github.com/tuempresa/goyujin"
)

func main() {
    logger := goyujin.MustNew()
    defer logger.Close()
    
    r := gin.New()
    r.Use(goyujin.GinMiddleware(logger))
    
    r.GET("/api/users", func(c *gin.Context) {
        // Your handler - automatically logged
        c.JSON(200, gin.H{"users": []string{"alice", "bob"}})
    })
    
    r.Run(":8080")
}
```

### Echo

```go
import (
    "github.com/labstack/echo/v4"
    "github.com/tuempresa/goyujin"
)

func main() {
    logger := goyujin.MustNew()
    defer logger.Close()
    
    e := echo.New()
    e.Use(goyujin.EchoMiddleware(logger))
    
    e.GET("/api/users", func(c echo.Context) error {
        return c.JSON(200, map[string]interface{}{"users": []string{"alice", "bob"}})
    })
    
    e.Start(":8080")
}
```

### Standard HTTP

```go
import (
    "net/http"
    "github.com/tuempresa/goyujin"
)

func main() {
    logger := goyujin.MustNew()
    defer logger.Close()
    
    mux := http.NewServeMux()
    mux.HandleFunc("/api/users", handleUsers)
    
    // Wrap with audit middleware
    handler := goyujin.HTTPMiddleware(logger)(mux)
    
    http.ListenAndServe(":8080", handler)
}
```

### Chi

```go
import (
    "github.com/go-chi/chi/v5"
    "github.com/tuempresa/goyujin"
)

func main() {
    logger := goyujin.MustNew()
    defer logger.Close()
    
    r := chi.NewRouter()
    r.Use(goyujin.ChiMiddleware(logger))
    
    r.Get("/api/users", handleUsers)
    
    http.ListenAndServe(":8080", r)
}
```

## Configuration Options

| Option | Description | Default |
|--------|-------------|---------|
| `WithLogDir(dir)` | Set log directory | `./logs` |
| `WithRotation(duration)` | Set rotation interval | `72h` |
| `WithMaxSize(bytes)` | Max file size before rotation | `100MB` |
| `WithTimeZone(tz)` | Timezone for timestamps | `UTC` |
| `WithAsync(buffer)` | Enable async with buffer size | Disabled |
| `WithCompression()` | Compress rotated logs | Disabled |

## Log Entry Fields

```go
type Entry struct {
    Timestamp      time.Time   // Automatic
    UserID         string      // User identifier
    Action         string      // Action performed
    Response       int         // HTTP status code
    Error          *string     // Error message if any
    Parameters     string      // Query parameters
    Query          string      // Database query
    Body           interface{} // Request/Response body
    AdditionalInfo string      // Extra context
    TraceID        string      // Request trace ID
    SessionID      string      // Session identifier
    IP             string      // Client IP
    UserAgent      string      // User agent
    Method         string      // HTTP method
    Path           string      // Request path
    Duration       int64       // Duration in ms
}
```

## Advanced Usage

### Custom Audit Function

```go
func AuditAction(logger goyujin.Logger, userID, action string, data interface{}) {
    ctx := context.Background()
    logger.Log(ctx, goyujin.Entry{
        UserID:   userID,
        Action:   action,
        Response: 200,
        Body:     data,
        Timestamp: time.Now(),
    })
}

// Usage
AuditAction(logger, "admin", "DELETE_USER", map[string]string{
    "deleted_user": "user456",
    "reason": "Terms violation",
})
```

### Sensitive Data Handling

```go
// Encode sensitive queries
query := "SELECT * FROM users WHERE ssn = '123-45-6789'"
encodedQuery := base64.StdEncoding.EncodeToString([]byte(query))

logger.Log(ctx, goyujin.Entry{
    UserID: "admin",
    Action: "SENSITIVE_QUERY",
    Query:  encodedQuery,
    AdditionalInfo: "Query contains PII - encoded",
})
```

### Error Tracking

```go
func HandleError(logger goyujin.Logger, err error, context string) {
    if err != nil {
        errStr := err.Error()
        logger.Log(ctx, goyujin.Entry{
            UserID:   getCurrentUser(),
            Action:   "ERROR",
            Response: 500,
            Error:    &errStr,
            AdditionalInfo: context,
        })
    }
}
```

## Statistics

```go
stats := logger.Stats()
fmt.Printf("Total log files: %d\n", stats.TotalFiles)
fmt.Printf("Total size: %.2f MB\n", stats.TotalSizeMB)
fmt.Printf("Log directory: %s\n", stats.LogDirectory)
if stats.OldestLog != nil {
    fmt.Printf("Oldest log: %s\n", stats.OldestLog.Format(time.RFC3339))
}
```

## Performance Considerations

### Async Logging
For high-throughput applications, enable async logging:

```go
logger, _ := goyujin.New(
    goyujin.WithAsync(10000), // Buffer up to 10k entries
)
```

### Batch Operations
For bulk operations, consider batching:

```go
entries := []goyujin.Entry{
    {UserID: "user1", Action: "ACTION1", Response: 200},
    {UserID: "user2", Action: "ACTION2", Response: 201},
}

for _, entry := range entries {
    logger.Log(ctx, entry)
}
```

## Migration from Direct File Logging

If you're migrating from direct file logging:

```go
// Before
file.WriteString(fmt.Sprintf("%s|%s|%d\n", time.Now(), userID, statusCode))

// After
logger.Log(ctx, goyujin.Entry{
    UserID:   userID,
    Response: statusCode,
})
```

## Best Practices

1. **Always close the logger** when your application shuts down
2. **Use async logging** for high-throughput applications
3. **Set appropriate rotation** policies based on your compliance needs
4. **Include trace IDs** for distributed tracing
5. **Log at appropriate levels** - not everything needs audit logging
6. **Secure sensitive data** - encode or hash when necessary
7. **Monitor disk space** - set up alerts for log directory size

## Testing

```go
func TestAuditLogging(t *testing.T) {
    // Create logger with test directory
    logger, err := goyujin.New(
        goyujin.WithLogDir(t.TempDir()),
    )
    require.NoError(t, err)
    defer logger.Close()
    
    // Test logging
    err = logger.Log(context.Background(), goyujin.Entry{
        UserID:   "test_user",
        Action:   "TEST_ACTION",
        Response: 200,
    })
    assert.NoError(t, err)
    
    // Verify stats
    stats := logger.Stats()
    assert.Equal(t, 1, stats.TotalFiles)
}
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see LICENSE file for details

## Support

For issues, questions, or suggestions, please open an issue on GitHub.