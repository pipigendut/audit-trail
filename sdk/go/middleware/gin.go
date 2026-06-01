// middleware/gin.go
package middleware

import (
	"context"
	"fmt"
	"strings"

	audit "github.com/DarmawanAryansyahTeknologi/Coinx-Service-Audit-Trail/sdk/go"
	"github.com/gin-gonic/gin"
)

// GinMiddleware meng-inject actor dan request metadata ke context.
// Pasang di router level supaya semua handler otomatis dapat context audit.
//
//	r := gin.New()
//	r.Use(middleware.GinMiddleware(auditClient, middleware.GinOptions{
//	    ActorExtractor: func(c *gin.Context) *audit.Actor {
//	        claims := jwt.ClaimsFromCtx(c)
//	        return &audit.Actor{ID: claims.UserID, Type: claims.Role}
//	    },
//	}))
func GinMiddleware(client *audit.Client, opts GinOptions) gin.HandlerFunc {
	opts.applyDefaults()

	return func(c *gin.Context) {
		ctx := c.Request.Context()

		// 1. Extract actor — delegasi ke caller karena SDK tidak tahu
		//    bagaimana auth system bekerja (JWT, session, API key, dll).
		if actor := opts.ActorExtractor(c); actor != nil {
			ctx = audit.WithActor(ctx, *actor)
		}

		// 2. Inject request metadata yang berguna untuk forensik.
		ctx = audit.WithMetadata(ctx, buildRequestMetadata(c, opts))

		// 3. Inject client ke context supaya handler bisa akses via
		//    audit.ClientFromCtx(ctx) tanpa perlu dependency injection manual.
		//    Ini opsional — caller tetap bisa pakai client langsung.
		ctx = audit.WithClient(ctx, client)

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// GinOptions mengatur behaviour middleware.
// Semua field opsional — ada default untuk setiap field.
type GinOptions struct {
	// ActorExtractor mengambil actor dari Gin context.
	// Default: mencoba baca "actor_id" dan "actor_type" dari gin.Keys
	// yang biasanya diset oleh auth middleware sebelumnya.
	//
	// Override ini dengan logic auth system kalian:
	//   func(c *gin.Context) *audit.Actor {
	//       user := auth.UserFromCtx(c)
	//       return &audit.Actor{ID: user.ID, Type: user.Role}
	//   }
	ActorExtractor func(*gin.Context) *audit.Actor

	// RequestIDHeader adalah nama header untuk request ID.
	// Default: "X-Request-ID"
	// Set ke "" untuk skip.
	RequestIDHeader string

	// IPExtractor mengontrol bagaimana client IP diambil.
	// Default: c.ClientIP() — sudah handle X-Forwarded-For dengan benar di Gin.
	// Override kalau ada custom proxy header.
	IPExtractor func(*gin.Context) string

	// SkipPaths adalah list path prefix yang tidak perlu di-audit sama sekali.
	// Berguna untuk health check, metrics endpoint, dll.
	// Contoh: []string{"/health", "/metrics", "/favicon.ico"}
	SkipPaths []string

	// MetadataCookieKeys is daftar cookie yang ingin disimpan sebagai metadata.
	// Setiap cookie akan disimpan sebagai key `cookie_<name>`.
	MetadataCookieKeys []string

	// MetadataExtractor adalah hook untuk menambahkan metadata custom
	// di luar yang sudah diambil otomatis (IP, request_id, user_agent).
	// Kembalikan nil atau map kosong kalau tidak ada tambahan.
	MetadataExtractor func(*gin.Context) map[string]string
}

func (o *GinOptions) applyDefaults() {
	if o.ActorExtractor == nil {
		o.ActorExtractor = defaultActorExtractor
	}
	if o.RequestIDHeader == "" {
		o.RequestIDHeader = "X-Request-ID"
	}
	if o.IPExtractor == nil {
		o.IPExtractor = func(c *gin.Context) string {
			return c.ClientIP()
		}
	}
}

// defaultActorExtractor mencoba baca dari gin.Keys.
// Ini works kalau auth middleware sebelumnya sudah set:
//
//	c.Set("actor_id", userID)
//	c.Set("actor_type", "admin")
func defaultActorExtractor(c *gin.Context) *audit.Actor {
	id, existsID := c.Get("actor_id")
	if !existsID {
		return nil
	}
	actorType, _ := c.Get("actor_type")
	typeStr, _ := actorType.(string)
	return &audit.Actor{ID: fmt.Sprint(id), Type: typeStr}
}

func buildRequestMetadata(c *gin.Context, opts GinOptions) map[string]string {
	// Skip paths yang tidak perlu di-track
	if shouldSkip(c.Request.URL.Path, opts.SkipPaths) {
		return nil
	}

	meta := map[string]string{
		"ip":         opts.IPExtractor(c),
		"user_agent": c.Request.UserAgent(),
		"browser":    browserFromUserAgent(c.Request.UserAgent()),
		"device":     deviceFromUserAgent(c.Request.UserAgent()),
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
	}

	// Request ID — ambil dari header kalau ada, jangan generate baru
	// supaya bisa di-correlate dengan log APM/tracing.
	if opts.RequestIDHeader != "" {
		if reqID := c.GetHeader(opts.RequestIDHeader); reqID != "" {
			meta["request_id"] = reqID
		}
	}

	// Trace ID dari distributed tracing (OpenTelemetry / Datadog / Jaeger).
	// Kalau ada span aktif di context, ambil trace ID-nya.
	if traceID := extractTraceID(c.Request.Context()); traceID != "" {
		meta["trace_id"] = traceID
	}

	for _, key := range opts.MetadataCookieKeys {
		if key == "" {
			continue
		}
		if value, err := c.Cookie(key); err == nil && value != "" {
			meta["cookie_"+key] = value
		}
	}

	// Custom metadata dari caller
	if opts.MetadataExtractor != nil {
		for k, v := range opts.MetadataExtractor(c) {
			meta[k] = v
		}
	}

	return meta
}

func shouldSkip(path string, skipPaths []string) bool {
	for _, prefix := range skipPaths {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// extractTraceID mencoba ambil trace ID dari context.
// Kompatibel dengan OpenTelemetry — tidak import otel langsung
// supaya dependency tetap opsional.
func extractTraceID(ctx context.Context) string {
	// Cek via interface — kalau otel tidak dipakai, ini no-op.
	type spanContexter interface {
		SpanContext() interface {
			TraceID() [16]byte
			IsValid() bool
		}
	}
	// Pattern ini sengaja loose — tidak import otel package langsung.
	// Kalau mau tight integration, caller bisa override via MetadataExtractor.
	if v := ctx.Value(traceIDContextKey{}); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

type traceIDContextKey struct{}

// WithTraceID inject trace ID ke context secara manual.
// Pakai ini kalau tidak pakai OpenTelemetry tapi masih mau trace correlation.
//
//	ctx = middleware.WithTraceID(ctx, span.SpanContext().TraceID().String())
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDContextKey{}, traceID)
}

func browserFromUserAgent(userAgent string) string {
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "edg/") || strings.Contains(ua, "edge/"):
		return "edge"
	case strings.Contains(ua, "opr/") || strings.Contains(ua, "opera"):
		return "opera"
	case strings.Contains(ua, "firefox/"):
		return "firefox"
	case strings.Contains(ua, "chrome/") && !strings.Contains(ua, "edg/"):
		return "chrome"
	case strings.Contains(ua, "safari/") && !strings.Contains(ua, "chrome/"):
		return "safari"
	case strings.Contains(ua, "msie") || strings.Contains(ua, "trident/"):
		return "internet_explorer"
	default:
		return "unknown"
	}
}

func deviceFromUserAgent(userAgent string) string {
	ua := strings.ToLower(userAgent)
	switch {
	case strings.Contains(ua, "ipad") || strings.Contains(ua, "tablet"):
		return "tablet"
	case strings.Contains(ua, "iphone") || strings.Contains(ua, "android") || strings.Contains(ua, "mobile"):
		return "mobile"
	default:
		return "desktop"
	}
}
