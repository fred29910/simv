package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/svappc/simv/backend/internal/config"
)

// TokenPair contains access and refresh tokens.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// Claims extends jwt.RegisteredClaims with application-specific fields.
type Claims struct {
	UserID   uint     `json:"user_id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

// GenerateTokenPair creates both access and refresh JWT tokens for the given user.
// Access tokens are short-lived (configurable, default 15min); refresh tokens last
// longer (default 7 days) and are used for silent rotation.
func GenerateTokenPair(userID uint, username string, roles []string, cfg *config.Config) (*TokenPair, error) {
	// Access token: short-lived
	accessClaims := &Claims{
		UserID:   userID,
		Username: username,
		Roles:    roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.JWT.AccessExpiry) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(cfg.JWT.AccessSecret))
	if err != nil {
		return nil, err
	}

	// Refresh token: long-lived
	refreshClaims := &Claims{
		UserID:   userID,
		Username: username,
		Roles:    roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.JWT.RefreshExpiry) * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
		},
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString([]byte(cfg.JWT.RefreshSecret))
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(cfg.JWT.AccessExpiry) * 60,
	}, nil
}

// SetTokenCookies writes both tokens as HttpOnly Secure SameSite=Strict cookies.
// The csrf_token cookie is NOT HttpOnly so the frontend JS can read it for the
// Double Submit Cookie pattern.
func SetTokenCookies(c *gin.Context, tokens *TokenPair, cfg *config.Config) {
	sameSite := http.SameSiteStrictMode
	if cfg.CSRF.SameSite > 0 {
		sameSite = http.SameSite(cfg.CSRF.SameSite)
	}
	c.SetSameSite(sameSite)

	c.SetCookie("access_token", tokens.AccessToken,
		cfg.JWT.AccessExpiry*60,
		"/",
		"",
		true,
		true,
	)

	c.SetCookie("refresh_token", tokens.RefreshToken,
		cfg.JWT.RefreshExpiry*60,
		"/",
		"",
		true,
		true,
	)

	c.SetCookie("csrf_token", tokens.AccessToken,
		cfg.JWT.AccessExpiry*60,
		"/",
		"",
		true,
		false,
	)
}

// ClearTokenCookies removes all auth-related cookies by setting maxAge to -1.
func ClearTokenCookies(c *gin.Context) {
	c.SetCookie("access_token", "", -1, "/", "", true, true)
	c.SetCookie("refresh_token", "", -1, "/", "", true, true)
	c.SetCookie("csrf_token", "", -1, "/", "", true, false)
}

// parseToken validates and parses a JWT token string, returning the embedded Claims.
func parseToken(tokenString string, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, jwt.ErrSignatureInvalid
	}

	return claims, nil
}

// AuthRequired is a Gin middleware that validates the access_token cookie.
// If the access token is expired, it attempts silent rotation using the refresh_token.
// On successful validation or rotation, user info (user_id, username, roles) is
// injected into the Gin context for downstream handlers.
func AuthRequired(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		accessToken, err := c.Cookie("access_token")
		if err != nil || accessToken == "" {
			// Try refresh token rotation
			refreshToken, err := c.Cookie("refresh_token")
			if err != nil || refreshToken == "" {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error":   "unauthorized",
					"message": "请先登录",
				})
				return
			}

			// Validate refresh token
			claims, err := parseToken(refreshToken, cfg.JWT.RefreshSecret)
			if err != nil {
				ClearTokenCookies(c)
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"error":   "token_expired",
					"message": "登录已过期，请重新登录",
				})
				return
			}

			// Generate new token pair (rotation)
			newTokens, err := GenerateTokenPair(claims.UserID, claims.Username, claims.Roles, cfg)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": "token_generation_failed",
				})
				return
			}

			SetTokenCookies(c, newTokens, cfg)

			c.Set("user_id", claims.UserID)
			c.Set("username", claims.Username)
			c.Set("roles", claims.Roles)
			c.Next()
			return
		}

		// Validate access token
		claims, err := parseToken(accessToken, cfg.JWT.AccessSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "invalid_token",
				"message": "无效的访问令牌",
			})
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("roles", claims.Roles)
		c.Next()
	}
}

// GetCurrentUser extracts user info from the Gin context previously set by AuthRequired.
// Returns userID, username, roles, and a boolean indicating whether the extraction succeeded.
func GetCurrentUser(c *gin.Context) (uint, string, []string, bool) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	roles, _ := c.Get("roles")

	uid, ok1 := userID.(uint)
	uname, ok2 := username.(string)
	r, ok3 := roles.([]string)

	if !ok1 || !ok2 || !ok3 {
		return 0, "", nil, false
	}
	return uid, uname, r, true
}
