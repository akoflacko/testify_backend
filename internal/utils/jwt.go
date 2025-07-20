package utils

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"server/internal/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT-related constants
const (
	// Change these for production - use environment variables
	accessTokenSecretKey  = "your_super_strong_access_secret_key"  // Use env var in production
	refreshTokenSecretKey = "your_super_strong_refresh_secret_key" // Use env var in production

	// Token durations
	accessTokenDuration  = 15 * time.Minute
	refreshTokenDuration = 7 * 24 * time.Hour
)

// TokenTypes
type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
)

// Common token validation errors
var (
	ErrTokenExpired           = errors.New("token has expired")
	ErrTokenInvalid           = errors.New("token is invalid")
	ErrTokenMalformed         = errors.New("token is malformed")
	ErrTokenSignatureInvalid  = errors.New("token signature is invalid")
	ErrTokenNotFound          = errors.New("token not provided")
	ErrTokenClaimsInvalid     = errors.New("token claims are invalid")
	ErrTokenRevoked           = errors.New("token has been revoked")
	ErrTokenIssuedInFuture    = errors.New("token issued in the future")
	ErrTokenInvalidAudience   = errors.New("token audience is invalid")
	ErrInsufficientPermission = errors.New("insufficient permission")
)

// TokenClaims extends standard JWT claims
type TokenClaims struct {
	jwt.RegisteredClaims
	UserID string   `json:"user_id"`
	Role   string   `json:"role,omitempty"`
	Scopes []string `json:"scopes,omitempty"` // Optional permission scopes
}

// DefaultJWTConfig provides default configuration
func DefaultJWTConfig() *config.JWTConfig {
	return &config.JWTConfig{
		AccessSecret:         accessTokenSecretKey,
		RefreshSecret:        refreshTokenSecretKey,
		AccessDuration:       accessTokenDuration,
		RefreshDuration:      refreshTokenDuration,
		Issuer:               "api.mydomain.com",
		EnableRotation:       false,
		TokenRevocationCheck: true,
	}
}

// JWT handles token generation and validation
type JWT struct {
	config *config.JWTConfig
	// Optional dependencies for advanced features
	// tokenBlacklist TokenBlacklistRepository
}

// NewJWT creates a new JWT handler
func NewJWT(config *config.JWTConfig) *JWT {
	if config.AccessSecret == "" {
		config.AccessSecret = accessTokenSecretKey
	}
	if config.RefreshSecret == "" {
		config.RefreshSecret = refreshTokenSecretKey
	}
	if config.AccessDuration == 0 {
		config.AccessDuration = accessTokenDuration
	}
	if config.RefreshDuration == 0 {
		config.RefreshDuration = refreshTokenDuration
	}
	if config.Issuer == "" {
		config.Issuer = "api.mydomain.com"
	}

	return &JWT{
		config: config,
	}
}

// WithBlacklist adds blacklist repository for token revocation
/*
func (j *JWT) WithBlacklist(blacklist TokenBlacklistRepository) *JWT {
	j.tokenBlacklist = blacklist
	return j
}
*/

// GenerateAccessToken creates a new access token for a user
func (j *JWT) GenerateAccessToken(userID string, role string) (string, error) {
	return j.generateToken(userID, role, nil, AccessToken)
}

// GenerateRefreshToken creates a new refresh token for a user
func (j *JWT) GenerateRefreshToken(userID string) (string, error) {
	return j.generateToken(userID, "", nil, RefreshToken)
}

// GenerateTokenPair creates both access and refresh tokens
func (j *JWT) GenerateTokenPair(userID string, role string, scopes []string) (accessToken, refreshToken string, err error) {
	accessToken, err = j.generateToken(userID, role, scopes, AccessToken)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err = j.generateToken(userID, "", nil, RefreshToken)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return accessToken, refreshToken, nil
}

// generateToken creates a new token of specified type
func (j *JWT) generateToken(userID, role string, scopes []string, tokenType TokenType) (string, error) {
	now := time.Now()
	jti, err := generateTokenID()
	if err != nil {
		return "", fmt.Errorf("failed to generate token ID: %w", err)
	}

	var expirationTime time.Time
	var secret string

	switch tokenType {
	case AccessToken:
		expirationTime = now.Add(j.config.AccessDuration)
		secret = j.config.AccessSecret
	case RefreshToken:
		expirationTime = now.Add(j.config.RefreshDuration)
		secret = j.config.RefreshSecret
	default:
		return "", errors.New("invalid token type")
	}

	claims := TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    j.config.Issuer,
			ID:        jti,
		},
		UserID: userID,
		Role:   role,
		Scopes: scopes,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// ValidateAccessToken validates an access token and returns its claims
func (j *JWT) ValidateAccessToken(tokenString string) (*TokenClaims, error) {
	return j.validateToken(tokenString, j.config.AccessSecret)
}

// ValidateRefreshToken validates a refresh token and returns its claims
func (j *JWT) ValidateRefreshToken(tokenString string) (*TokenClaims, error) {
	return j.validateToken(tokenString, j.config.RefreshSecret)
}

// validateToken validates a token and returns its claims
func (j *JWT) validateToken(tokenString, secret string) (*TokenClaims, error) {
	if tokenString == "" {
		return nil, ErrTokenNotFound
	}

	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing algorithm
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		// Detailed error handling
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, ErrTokenExpired
		case errors.Is(err, jwt.ErrTokenMalformed):
			return nil, ErrTokenMalformed
		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return nil, ErrTokenSignatureInvalid
		default:
			return nil, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
		}
	}

	if !token.Valid {
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok {
		return nil, ErrTokenClaimsInvalid
	}

	// Additional security checks
	now := time.Now()

	// Check if token was issued in the future (clock skew)
	if claims.IssuedAt != nil && claims.IssuedAt.After(now.Add(5*time.Minute)) {
		return nil, ErrTokenIssuedInFuture
	}

	// Check if token has been revoked
	if j.config.TokenRevocationCheck && claims.ID != "" {
		// In a real implementation, you would check your blacklist repository here
		// isRevoked, err := j.tokenBlacklist.IsRevoked(claims.ID)
		// if err != nil || isRevoked {
		//    return nil, ErrTokenRevoked
		// }
	}

	return claims, nil
}

// ExtractBearerToken extracts the token from the Authorization header
func ExtractBearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", ErrTokenNotFound
	}

	const prefix = "Bearer "
	if len(authHeader) <= len(prefix) || authHeader[:len(prefix)] != prefix {
		return "", ErrTokenMalformed
	}

	return authHeader[len(prefix):], nil
}

// RevokeToken adds a token to the blacklist
func (j *JWT) RevokeToken(tokenID string, expiresAt time.Time) error {
	// In a real implementation, this would add the token to a blacklist
	// return j.tokenBlacklist.Add(tokenID, expiresAt)
	return nil
}

// HasScope checks if the claims have a specific permission scope
func HasScope(claims *TokenClaims, requiredScope string) bool {
	if claims == nil || len(claims.Scopes) == 0 {
		return false
	}

	for _, scope := range claims.Scopes {
		if scope == requiredScope || scope == "*" {
			return true
		}
	}

	return false
}

// HasRole checks if the claims have a specific role
func HasRole(claims *TokenClaims, requiredRole string) bool {
	return claims != nil && claims.Role == requiredRole
}

// GetUserID extracts user ID from claims
func GetUserID(claims *TokenClaims) (string, error) {
	if claims == nil || claims.UserID == "" {
		return "", errors.New("user ID not found in token")
	}
	return claims.UserID, nil
}

// generateTokenID creates a unique ID for token revocation
func generateTokenID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// GetExpirationTime returns token expiration time as Unix timestamp
func GetExpirationTime(claims *TokenClaims) (int64, error) {
	if claims == nil || claims.ExpiresAt == nil {
		return 0, errors.New("expiration time not found in token")
	}
	return claims.ExpiresAt.Unix(), nil
}

// ParseTokenFromRequest extracts and validates token from various sources
func (j *JWT) ParseTokenFromRequest(authHeader, cookieToken, queryToken string) (*TokenClaims, error) {
	var tokenString string

	// Try authorization header first
	if authHeader != "" {
		extractedToken, err := ExtractBearerToken(authHeader)
		if err == nil {
			tokenString = extractedToken
		}
	}

	// If no token in header, try cookie
	if tokenString == "" && cookieToken != "" {
		tokenString = cookieToken
	}

	// If still no token, try query parameter
	if tokenString == "" && queryToken != "" {
		tokenString = queryToken
	}

	if tokenString == "" {
		return nil, ErrTokenNotFound
	}

	// Validate the token (try access token first, then refresh)
	claims, err := j.ValidateAccessToken(tokenString)
	if err != nil {
		if errors.Is(err, ErrTokenSignatureInvalid) {
			// Might be a refresh token
			claims, err = j.ValidateRefreshToken(tokenString)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	return claims, nil
}

// EnforcePermission checks if claims have required scope and role
func EnforcePermission(claims *TokenClaims, requiredScope, requiredRole string) error {
	if claims == nil {
		return ErrInsufficientPermission
	}

	hasScope := requiredScope == "" || HasScope(claims, requiredScope)
	hasRole := requiredRole == "" || HasRole(claims, requiredRole)

	if !hasScope || !hasRole {
		return ErrInsufficientPermission
	}

	return nil
}

// RefreshTokens validates a refresh token and issues new token pair
func (j *JWT) RefreshTokens(refreshToken string) (accessToken, newRefreshToken string, err error) {
	// Validate the refresh token
	claims, err := j.ValidateRefreshToken(refreshToken)
	if err != nil {
		return "", "", fmt.Errorf("invalid refresh token: %w", err)
	}

	// Get expiration time to check token reuse
	// In a production environment, you'd implement a sliding window mechanism
	exp, _ := GetExpirationTime(claims)
	tokenID := claims.ID

	// In a real implementation, check if token has been used for refresh before
	// isUsed, checkErr := j.tokenBlacklist.IsRevoked(tokenID)
	// if checkErr != nil || isUsed {
	//     return "", "", ErrTokenRevoked
	// }

	// Generate new token pair
	accessToken, newRefreshToken, err = j.GenerateTokenPair(claims.UserID, claims.Role, claims.Scopes)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate new tokens: %w", err)
	}

	// Add old token to blacklist to prevent reuse
	// This is critical for refresh token rotation security
	expTime := time.Unix(exp, 0)
	_ = j.RevokeToken(tokenID, expTime)

	return accessToken, newRefreshToken, nil
}

// Utility functions

// IsMatchingRole checks if a user role matches required roles
func IsMatchingRole(userRole string, requiredRoles []string) bool {
	if len(requiredRoles) == 0 {
		return true // No roles required
	}

	for _, role := range requiredRoles {
		if role == "*" || role == userRole {
			return true
		}
	}

	return false
}

// GetUserIDFromToken is a convenience function to extract user ID from token string
func (j *JWT) GetUserIDFromToken(tokenString string) (string, error) {
	claims, err := j.ValidateAccessToken(tokenString)
	if err != nil {
		return "", err
	}

	return claims.UserID, nil
}

// =================== Additional helper methods ===================

// GetTokenRemainingTime returns the time until token expiration in seconds
func GetTokenRemainingTime(claims *TokenClaims) (int, error) {
	if claims == nil || claims.ExpiresAt == nil {
		return 0, errors.New("expiration time not found in token")
	}

	expTime := claims.ExpiresAt.Time
	remaining := time.Until(expTime).Seconds()
	if remaining < 0 {
		return 0, nil
	}

	return int(remaining), nil
}

// CopyClaimsWithNewExpiration creates a new claims object with updated expiration
func CopyClaimsWithNewExpiration(claims *TokenClaims, duration time.Duration) *TokenClaims {
	newClaims := *claims // Create a copy

	now := time.Now()
	newClaims.IssuedAt = jwt.NewNumericDate(now)
	newClaims.ExpiresAt = jwt.NewNumericDate(now.Add(duration))

	return &newClaims
}

// TokenToString converts a token to a signed string
func (j *JWT) TokenToString(claims *TokenClaims, tokenType TokenType) (string, error) {
	var secret string

	switch tokenType {
	case AccessToken:
		secret = j.config.AccessSecret
	case RefreshToken:
		secret = j.config.RefreshSecret
	default:
		return "", errors.New("invalid token type")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
