package helper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/julienschmidt/httprouter"
)

const defaultMaxBodyBytes = 1 << 20 // 1 MB

type ipBucket struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

// RateLimiter implements a goroutine-safe per-IP token bucket throttler
// with a background goroutine for cleaning up stale IP entries.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*ipBucket
	rps     float64
	burst   float64
}

// NewRateLimiter creates a RateLimiter and starts a background cleanup goroutine
// that stops when ctx is cancelled.
func NewRateLimiter(ctx context.Context, rps float64, burst int) *RateLimiter {
	if rps <= 0 {
		rps = 10
	}
	if burst <= 0 {
		burst = 20
	}

	rl := &RateLimiter{
		buckets: make(map[string]*ipBucket),
		rps:     rps,
		burst:   float64(burst),
	}

	go rl.cleanupLoop(ctx)
	return rl
}

func (rl *RateLimiter) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			rl.evictStale(5 * time.Minute)
		}
	}
}

func (rl *RateLimiter) evictStale(maxAge time.Duration) {
	now := NowWIB()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	for ip, b := range rl.buckets {
		if now.Sub(b.lastSeen) > maxAge {
			delete(rl.buckets, ip)
		}
	}
}

// Allow checks whether the given client IP has tokens available.
func (rl *RateLimiter) Allow(ip string) bool {
	now := NowWIB()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, exists := rl.buckets[ip]
	if !exists {
		rl.buckets[ip] = &ipBucket{
			tokens:     rl.burst - 1,
			lastRefill: now,
			lastSeen:   now,
		}
		return true
	}

	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * rl.rps
	if b.tokens > rl.burst {
		b.tokens = rl.burst
	}
	b.lastRefill = now
	b.lastSeen = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// ExtractClientIP resolves the client IP from X-Forwarded-For, X-Real-IP, or RemoteAddr.
func ExtractClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ThrottleHandler wraps an http.Handler with per-IP rate limiting (429 Too Many Requests).
func ThrottleHandler(limiter *RateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if limiter != nil {
			ip := ExtractClientIP(r)
			if !limiter.Allow(ip) {
				w.Header().Set("Retry-After", "1")
				endpoint := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
				TooManyRequests(w, "Terlalu banyak permintaan, silakan coba beberapa saat lagi", endpoint)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// ThrottleRoute wraps an httprouter.Handle with per-IP rate limiting.
func ThrottleRoute(limiter *RateLimiter, next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		if limiter != nil {
			ip := ExtractClientIP(r)
			if !limiter.Allow(ip) {
				w.Header().Set("Retry-After", "1")
				endpoint := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
				TooManyRequests(w, "Terlalu banyak permintaan, silakan coba beberapa saat lagi", endpoint)
				return
			}
		}
		next(w, r, ps)
	}
}

// RecoverHandler catches panics (runtime errors), logs endpoint + stack to terminal,
// and returns a 500 Internal Server Error JSON response.
func RecoverHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				file, line, fn := CapturePosition(3)
				endpoint := fmt.Sprintf("%s %s", r.Method, r.URL.Path)
				appErr := &AppError{
					Category:   ErrCategoryRuntime,
					StatusCode: StatusInternalServerError,
					Message:    "Terjadi runtime error pada server",
					Err:        fmt.Errorf("panic: %v\n%s", rec, debug.Stack()),
					File:       file,
					Line:       line,
					Function:   fn,
					Endpoint:   endpoint,
					Timestamp:  NowWIBTime(),
				}
				LogErrorToTerminal(appErr)
				InternalServerError(w, appErr.Message, endpoint)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

// RequestLoggerHandler logs every HTTP request with UTC+7 timestamp, status, duration, and IP.
func RequestLoggerHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := NowWIB()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Printf("[HTTP] %s | %d | %s %s | ip=%s | duration=%s",
			FormatWIB(start),
			rec.status,
			r.Method,
			r.URL.Path,
			ExtractClientIP(r),
			time.Since(start).Round(time.Millisecond),
		)
	})
}

// CORSHandler adds standard CORS headers for frontend integration (supports HttpOnly cookies).
func CORSHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")

		if r.Method == http.MethodOptions {
			w.WriteHeader(StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// DecodeJSON decodes a JSON request body safely with size limit and strict field checking.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, defaultMaxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return NewAppError(ErrCategorySyntax, StatusBadRequest, "Request body tidak boleh kosong", err)
		}
		return ClassifyError(err)
	}
	return nil
}
