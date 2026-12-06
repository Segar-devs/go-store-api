// Rate limiting por IP para proteger contra fuerza bruta y abuso.
package middleware

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// visitor guarda el limiter de cada IP.
type visitor struct {
	limiter  *rate.Limiter
	lastSeen int64
}

// RateLimiter limita las peticiones por IP usando token bucket.
// - rps: peticiones permitidas por segundo.
// - burst: ráfaga máxima inicial.
type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	r        rate.Limit
	b        int
}

// NewRateLimiter crea un rate limiter en memoria.
func NewRateLimiter(rps rate.Limit, burst int) *RateLimiter {
	return &RateLimiter{
		visitors: make(map[string]*visitor),
		r:        rps,
		b:        burst,
	}
}

// getLimiter devuelve (o crea) el limiter de una IP.
func (rl *RateLimiter) getLimiter(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, ok := rl.visitors[ip]
	if !ok {
		limiter := rate.NewLimiter(rl.r, rl.b)
		rl.visitors[ip] = &visitor{limiter: limiter}
		return limiter
	}
	return v.limiter
}

// Limit es el middleware que aplica el rate limit por IP.
func (rl *RateLimiter) Limit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := rl.getLimiter(ip)

		if !limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "demasiadas peticiones, intenta de nuevo en unos segundos",
			})
			return
		}
		c.Next()
	}
}
