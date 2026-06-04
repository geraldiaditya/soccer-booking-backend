package middlewares

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"soccer-booking-backend/config"
	"soccer-booking-backend/internal/shared/common"
	"soccer-booking-backend/internal/shared/constants"
	"soccer-booking-backend/pkg/logger"
	"soccer-booking-backend/pkg/response"

	"github.com/didip/tollbooth"
	"github.com/didip/tollbooth/limiter"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	User *common.UserResponse
	jwt.RegisteredClaims
}

const apiKeyMaxAge = 5 * time.Minute

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		requestID := uuid.New().String()
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)

		c.Next()

		timeStamp := time.Now()
		latency := timeStamp.Sub(start)

		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		logger.Log.WithFields(map[string]interface{}{
			"method":     method,
			"path":       path,
			"status":     statusCode,
			"latency_ms": latency.Milliseconds(),
			"client_ip":  clientIP,
			"request_id": requestID,
		}).Info("request completed")
	}
}

func HandlePanic() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				requestID, _ := c.Get("request_id")
				logger.Log.WithFields(map[string]interface{}{
					"request_id": requestID,
				}).Errorf("Recovered from panic: %v", r)
				c.JSON(http.StatusInternalServerError, response.Response{
					Status:    constants.Error,
					Message:   common.ErrInternalServerError.Error(),
					RequestId: fmt.Sprintf("%v", requestID),
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			var fieldErrors validator.ValidationErrors

			if errors.As(err, &fieldErrors) {
				errMessage := http.StatusText(http.StatusUnprocessableEntity)
				errResponse := common.ErrValidationResponse(err)
				response.HttpResponse(response.ParamHTTPResp{
					Code:    http.StatusUnprocessableEntity,
					Message: &errMessage,
					Data:    errResponse,
					Err:     err,
					Gin:     c,
				})
				return
			}

			code := http.StatusBadRequest
			if common.ErrMapping(err) {
				switch {
				case errors.Is(err, common.ErrUnauthorized):
					code = http.StatusUnauthorized
				case errors.Is(err, common.ErrForbidden):
					code = http.StatusForbidden
				case errors.Is(err, common.ErrNotFound), errors.Is(err, common.ErrUserNotFound):
					code = http.StatusNotFound
				case errors.Is(err, common.ErrInternalServerError), errors.Is(err, common.ErrSQLError):
					code = http.StatusInternalServerError
				}
			}

			response.HttpResponse(response.ParamHTTPResp{
				Code: code,
				Err:  err,
				Gin:  c,
			})
		}
	}
}

func RateLimiter(limit *limiter.Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := tollbooth.LimitByRequest(limit, c.Writer, c.Request)
		if err != nil {
			logger.Log.WithFields(map[string]interface{}{
				"path": c.Request.URL.Path,
			}).Warn("Rate limit exceeded")

			c.Header("Retry-After", "60")
			response.HttpResponse(response.ParamHTTPResp{
				Code: http.StatusTooManyRequests,
				Err:  common.ErrTooManyRequests,
				Gin:  c,
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func extractBearerToken(token string) string {
	arrayToken := strings.Fields(token)
	if len(arrayToken) == 2 {
		return arrayToken[1]
	}
	return ""
}

func responseUnauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, response.Response{
		Status:  constants.Error,
		Message: message,
	})
	c.Abort()
}

func validateAPIKey(c *gin.Context) error {
	apiKey := c.GetHeader(constants.XApiKey)
	requestAt := c.GetHeader(constants.XRequestAt)
	serviceName := c.GetHeader(constants.XServiceName)

	if apiKey == "" || requestAt == "" || serviceName == "" {
		return common.ErrUnauthorized
	}

	requestAtUnix, err := strconv.ParseInt(requestAt, 10, 64)
	if err != nil {
		return common.ErrUnauthorized
	}

	requestTime := time.Unix(requestAtUnix, 0)
	if time.Since(requestTime) > apiKeyMaxAge || time.Until(requestTime) > apiKeyMaxAge {
		return common.ErrUnauthorized
	}

	signatureKey := config.Config.SignatureKey

	validateKey := fmt.Sprintf("%s:%s:%s", serviceName, signatureKey, requestAt)

	hash := sha256.New()
	hash.Write([]byte(validateKey))
	resultHash := hex.EncodeToString(hash.Sum(nil))

	if !hmac.Equal([]byte(apiKey), []byte(resultHash)) {
		return common.ErrUnauthorized
	}
	return nil
}

func validateBearerToken(c *gin.Context, token string) error {
	if !strings.HasPrefix(token, "Bearer ") {
		return common.ErrUnauthorized
	}

	tokenString := extractBearerToken(token)
	if tokenString == "" {
		return common.ErrUnauthorized
	}

	claims := &Claims{}
	tokenJwt, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, common.ErrInvalidToken
		}
		jwtSecret := []byte(config.Config.JwtSecretKey)
		return jwtSecret, nil
	})
	if err != nil || !tokenJwt.Valid {
		return common.ErrUnauthorized
	}
	tokenExists, err := common.ExistsJWT(c.Request.Context(), tokenString)
	if err != nil || !tokenExists {
		return common.ErrUnauthorized
	}
	userLogin := c.Request.WithContext(context.WithValue(c.Request.Context(), constants.UserLogin, claims.User))
	c.Request = userLogin
	c.Set(constants.Token, tokenString)
	return nil
}

func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var err error
		token := c.GetHeader(constants.Authorization)
		if token == "" {
			responseUnauthorized(c, common.ErrUnauthorized.Error())
			return
		}
		err = validateBearerToken(c, token)
		if err != nil {
			responseUnauthorized(c, err.Error())
			return
		}
		c.Next()
	}
}

func AuthenticateWithoutToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		err := validateAPIKey(c)
		if err != nil {
			responseUnauthorized(c, err.Error())
			return
		}
		c.Next()
	}
}

func contains(roles []string, role string) bool {
	for _, r := range roles {
		if strings.EqualFold(r, role) {
			return true
		}
	}
	return false
}

// IUserService exposes a minimal service contract to perform role validations, avoiding dependency cycles.
type IUserService interface {
	GetUserLogin(ctx context.Context) (*common.UserResponse, error)
}

func CheckRole(roles []string, userService IUserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, err := userService.GetUserLogin(c.Request.Context())
		if err != nil {
			responseUnauthorized(c, common.ErrUnauthorized.Error())
			return
		}

		if !contains(roles, user.Role) {
			responseUnauthorized(c, common.ErrUnauthorized.Error())
			return
		}
		c.Next()
	}
}

// AuthorizeOwnerOrAdmin ensures the authenticated user can access only their own
// resource (matched by the :uuid path parameter) unless they are an admin.
func AuthorizeOwnerOrAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		userLogin, ok := c.Request.Context().Value(constants.UserLogin).(*common.UserResponse)
		if !ok || userLogin == nil {
			responseUnauthorized(c, common.ErrUnauthorized.Error())
			return
		}
		paramUUID := c.Param("uuid")
		isOwner := userLogin.UUID.String() == paramUUID
		isAdmin := strings.EqualFold(userLogin.Role, constants.Admin)
		if !isOwner && !isAdmin {
			c.JSON(http.StatusForbidden, response.Response{
				Status:  constants.Error,
				Message: common.ErrForbidden.Error(),
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowedOrigins := config.Config.AllowedOrigins
		origin := c.GetHeader("Origin")

		allowed := false
		wildcard := false
		if len(allowedOrigins) == 0 || config.Config.AppEnv == "local" {
			allowed = true
		} else {
			for _, o := range allowedOrigins {
				if o == "*" {
					allowed = true
					wildcard = true
					break
				}
				if o == origin {
					allowed = true
					break
				}
			}
		}

		if allowed && origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
		} else if len(allowedOrigins) == 0 || wildcard {
			c.Header("Access-Control-Allow-Origin", "*")
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, x-service-name, x-apikey, x-request-at")
		c.Header("Access-Control-Max-Age", "43200")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}
