package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"nft-marketplace/config"
	"nft-marketplace/internal/db"
	"nft-marketplace/internal/models"
	"nft-marketplace/pkg/constants"
	"nft-marketplace/pkg/utils"
	"strings"

	jwtmiddleware "github.com/auth0/go-jwt-middleware"
	"github.com/form3tech-oss/jwt-go"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Auth - entity
type Auth struct {
	audience string
	domain   string
	dbStore  *db.Database
}

// Jwk - represents key entity
type Jwk struct {
	Keys []JSONWebKeys `json:"keys"`
}

// JSONWebKeys - represents keys
type JSONWebKeys struct {
	Kty string   `json:"kty"`
	Kid string   `json:"kid"`
	Use string   `json:"use"`
	N   string   `json:"n"`
	E   string   `json:"e"`
	X5c []string `json:"x5c"`
}

// NewAuth - new auth
func NewAuth(audience, domain string, dbStore *db.Database) *Auth {
	return &Auth{
		audience: audience,
		domain:   domain,
		dbStore:  dbStore,
	}
}

// GetJWTMiddlewareHandler - Auth0 JWT validation handler
func (a *Auth) GetJWTMiddlewareHandler() *jwtmiddleware.JWTMiddleware {
	return jwtmiddleware.New(jwtmiddleware.Options{
		Extractor: func(r *http.Request) (string, error) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				return "", errors.New("missing or invalid Authorization header")
			}
			return jwtmiddleware.FromAuthHeader(r)
		},
		ValidationKeyGetter: func(token *jwt.Token) (interface{}, error) {
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return nil, errors.New("invalid token claims")
			}

			if !claims.VerifyAudience(a.audience, false) {
				return nil, errors.New("invalid audience")
			}

			if !claims.VerifyIssuer(a.domain, false) {
				return nil, errors.New("invalid issuer")
			}

			cert, err := a.getPemCert(token)
			if err != nil {
				return nil, err
			}
			return jwt.ParseRSAPublicKeyFromPEM([]byte(cert))
		},
		SigningMethod: jwt.SigningMethodRS256,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err string) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"Status":  "FAILURE",
				"Code":    http.StatusUnauthorized,
				"Message": err, // "missing or invalid Authorization header" etc.
			})
		},
	})
}

func (a *Auth) getPemCert(token *jwt.Token) (string, error) {
	cert := ""
	resp, err := http.Get(a.domain + ".well-known/jwks.json")
	if err != nil {
		return cert, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	var jwk Jwk
	if err := json.NewDecoder(resp.Body).Decode(&jwk); err != nil {
		return cert, err
	}

	for _, key := range jwk.Keys {
		if token.Header["kid"] == key.Kid {
			cert = "-----BEGIN CERTIFICATE-----\n" + key.X5c[0] + "\n-----END CERTIFICATE-----"
		}
	}
	if cert == "" {
		return cert, errors.New("unable to find appropriate key")
	}
	return cert, nil
}

// JWTMiddleware - Middleware
func (a *Auth) JWTMiddleware() gin.HandlerFunc {
	jwtHandler := a.GetJWTMiddlewareHandler()

	return func(c *gin.Context) {
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := r.Context().Value("user").(*jwt.Token)
			if !ok {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"Status":  "FAILURE",
					"Code":    http.StatusUnauthorized,
					"Message": "invalid token",
				})
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"Status":  "FAILURE",
					"Code":    http.StatusUnauthorized,
					"Message": "invalid claims",
				})
				return
			}

			// Extract user info from claims
			userInfo, err := a.ExtractUserInfoFromClaims(claims)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"Status":  "FAILURE",
					"Code":    http.StatusUnauthorized,
					"Message": err.Error(), // pass the actual error
				})
				return
			}

			if userInfo == nil || userInfo.UserID == "" {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"Status":  "FAILURE",
					"Code":    http.StatusUnauthorized,
					"Message": "user info empty",
				})
				return
			}

			// Put user info in Gin context for handlers
			c.Set(constants.UserInfoContextKey, userInfo)
			c.Set(constants.Role, userInfo.UserRole) // assuming UserInfo has Role field
			c.Next()
		})

		// Run Auth0 JWT middleware
		jwtHandler.Handler(h).ServeHTTP(c.Writer, c.Request)

		// Stop Gin chain if Auth0 middleware already handled error
		if c.Writer.Status() >= http.StatusBadRequest {
			c.Abort()
			return
		}
	}
}

// ExtractUserInfoFromClaims - Extract user info (Operator or Partner)
func (a *Auth) ExtractUserInfoFromClaims(claims jwt.MapClaims) (*models.UserInfo, error) {
	// 1. Extract email
	email, ok := claims["email"].(string)
	if !ok || email == "" {
		return nil, fmt.Errorf("missing email in token claims")
	}

	// 2. Extract role (first element if array)
	var role string
	if roles, ok := claims["role"].([]interface{}); ok && len(roles) > 0 {
		if r, ok := roles[0].(string); ok {
			role = strings.ToLower(r)
		}
	}
	if role == "" {
		return nil, fmt.Errorf("missing role in token claims")
	}
	role = strings.ToLower(role)

	// 3. Validate role
	// Allowed roles in lowercase
	allowedRoles := map[string]bool{
		strings.ToLower(constants.RoleAdmin):   true,
		strings.ToLower(constants.RoleAnalyst): true,
		strings.ToLower(constants.RoleManager): true,
		strings.ToLower(constants.RolePartner): true,
	}

	// Check if role is valid
	if !allowedRoles[role] {
		return nil, fmt.Errorf("invalid role in token claims: %s", role)
	}

	// 4. Fetch from DB
	if role != constants.RolePartner {
		// Operator flow
		var operator models.Operator
		if err := a.dbStore.DB.Debug().Table(constants.OperatorTable).
			Where("LOWER(email) = ?", strings.ToLower(email)).
			First(&operator).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("operator not found for email: %s", email)
			}
			return nil, err
		}

		// Ensure DB role matches token role
		if !utils.ContainsIgnoreCase(operator.Roles, role) {
			return nil, fmt.Errorf("role mismatch: token role %s, DB roles %v", role, operator.Roles)
		}
		if operator.Status == constants.StatusInactive {
			if err := a.dbStore.DB.Table(constants.OperatorTable).Where("LOWER(email) = ?", email).Model(&models.Operator{}).
				Where("operator_id = ?", operator.OperatorID.String()).
				Update("status", constants.StatusActive).Error; err != nil {
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, err
				}
			}
		}

		return &models.UserInfo{
			UserID:   operator.OperatorID.String(),
			UserRole: strings.Join(operator.Roles, ","),
			EmailID:  operator.Email,
			UserName: operator.Name,
		}, nil
	} else {
		var partner models.Partner
		if err := a.dbStore.DB.Table(constants.PartnerTable).
			Where("LOWER(email) = ?", strings.ToLower(email)).
			First(&partner).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("partner not found for email: %s", email)
			}
			return nil, err
		}

		// 5. Ensure DB role matches token role
		//if !utils.ContainsIgnoreCase(partner.Roles, role) {
		//	return nil, fmt.Errorf("role mismatch: token role %s, DB roles %v", role, partner.Roles)
		//}

		return &models.UserInfo{
			UserID: partner.PartnerID,
			//UserRole: strings.Join(partner.Roles, ","),
			UserRole: constants.PartnerTable,
			EmailID:  "partner.Email",
			UserName: partner.Name,
		}, nil
	}

}

func (a *Auth) RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.GetString(constants.Role)
		fmt.Println("userRole", userRole)         // from JWT claims
		fmt.Println("allowedRoles", allowedRoles) // from JWT claims

		for _, r := range allowedRoles {
			if userRole == r {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	}
}

// ReconAuthMiddleware - recon service
func (a *Auth) ReconAuthMiddleware(cfg config.JWTConfig) gin.HandlerFunc {
	if err := utils.ValidateReconJWTConfig(cfg); err != nil {
		panic("ReconAuthMiddleware: " + err.Error())

	}
	secret := []byte(cfg.Secret)
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"Status":  "FAILURE",
				"Code":    http.StatusUnauthorized,
				"Message": "missing or invalid recon Authorization header",
			})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("invalid signing method")
			}
			return secret, nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"Status":  "FAILURE",
				"Code":    http.StatusUnauthorized,
				"Message": "invalid token",
			})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"Status":  "FAILURE",
				"Code":    http.StatusUnauthorized,
				"Message": "invalid claims",
			})
			return
		}
		if claims["iss"] != cfg.Issuer || claims["src"] != cfg.Source || claims["type"] != cfg.TokenType {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"Status":  "FAILURE",
				"Code":    http.StatusUnauthorized,
				"Message": "invalid token metadata",
			})
			return
		}
		c.Next()
	}
}
