package goyujin

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/labstack/echo/v4"
)

// HTTPMiddleware creates a standard HTTP middleware
func HTTPMiddleware(logger Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Wrap response writer to capture status code
			wrapped := &responseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			// Add trace ID to context
			ctx := context.WithValue(r.Context(), "trace_id", generateTraceID())
			r = r.WithContext(ctx)

			// Process request
			next.ServeHTTP(wrapped, r)

			// Log the request
			entry := Entry{
				Timestamp: time.Now(),
				UserID:    getUserID(r),
				Action:    "HTTP_REQUEST",
				Response:  wrapped.statusCode,
				Method:    r.Method,
				Path:      r.URL.Path,
				Query:     r.URL.RawQuery,
				IP:        getClientIP(r),
				UserAgent: r.UserAgent(),
				Duration:  time.Since(start).Milliseconds(),
			}

			logger.Log(ctx, entry)
		})
	}
}

// GinMiddleware creates a Gin middleware
func GinMiddleware(logger Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Add trace ID
		traceID := generateTraceID()
		c.Set("trace_id", traceID)
		ctx := context.WithValue(c.Request.Context(), "trace_id", traceID)

		// Process request
		c.Next()

		// Log the request
		entry := Entry{
			Timestamp: time.Now(),
			UserID:    getUserIDFromGin(c),
			Action:    "HTTP_REQUEST",
			Response:  c.Writer.Status(),
			Method:    c.Request.Method,
			Path:      c.Request.URL.Path,
			Query:     c.Request.URL.RawQuery,
			IP:        c.ClientIP(),
			UserAgent: c.Request.UserAgent(),
			Duration:  time.Since(start).Milliseconds(),
			TraceID:   traceID,
		}

		// Add error if exists
		if len(c.Errors) > 0 {
			errStr := c.Errors.String()
			entry.Error = &errStr
		}

		logger.Log(ctx, entry)
	}
}

// EchoMiddleware creates an Echo middleware
func EchoMiddleware(logger Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Add trace ID
			traceID := generateTraceID()
			c.Set("trace_id", traceID)
			ctx := context.WithValue(c.Request().Context(), "trace_id", traceID)

			// Process request
			err := next(c)

			// Log the request
			entry := Entry{
				Timestamp: time.Now(),
				UserID:    getUserIDFromEcho(c),
				Action:    "HTTP_REQUEST",
				Response:  c.Response().Status,
				Method:    c.Request().Method,
				Path:      c.Request().URL.Path,
				Query:     c.Request().URL.RawQuery,
				IP:        c.RealIP(),
				UserAgent: c.Request().UserAgent(),
				Duration:  time.Since(start).Milliseconds(),
				TraceID:   traceID,
			}

			// Add error if exists
			if err != nil {
				errStr := err.Error()
				entry.Error = &errStr
			}

			logger.Log(ctx, entry)

			return err
		}
	}
}

// ChiMiddleware creates a Chi middleware
func ChiMiddleware(logger Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Get or create request ID
			requestID := middleware.GetReqID(r.Context())
			if requestID == "" {
				requestID = generateTraceID()
			}

			// Wrap response writer
			wrapped := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			// Process request
			next.ServeHTTP(wrapped, r)

			// Log the request
			entry := Entry{
				Timestamp: time.Now(),
				UserID:    getUserID(r),
				Action:    "HTTP_REQUEST",
				Response:  wrapped.Status(),
				Method:    r.Method,
				Path:      r.URL.Path,
				Query:     r.URL.RawQuery,
				IP:        getClientIP(r),
				UserAgent: r.UserAgent(),
				Duration:  time.Since(start).Milliseconds(),
				TraceID:   requestID,
			}

			logger.Log(r.Context(), entry)
		})
	}
}

// Helper types and functions

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func generateTraceID() string {
	// Simple implementation, you might want to use UUID
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Int63())
}

func getClientIP(r *http.Request) string {
	// Check headers for real IP
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	return r.RemoteAddr
}

func getUserID(r *http.Request) string {
	// Try to get user ID from common places
	if userID := r.Header.Get("X-User-ID"); userID != "" {
		return userID
	}
	if userID := r.Context().Value("user_id"); userID != nil {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}
	return "anonymous"
}

func getUserIDFromGin(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}
	return getUserID(c.Request)
}

func getUserIDFromEcho(c echo.Context) string {
	if userID := c.Get("user_id"); userID != nil {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}
	return getUserID(c.Request())
}
