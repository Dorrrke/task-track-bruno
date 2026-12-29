package auth

import (
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenKindAcess   = "access"
	tokenKindRefresh = "refresh"
)

type Claims struct {
	UserID uuid.UUID `json:"uid"`
	Kind   string    `json:"typ"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	RefreshTTL time.Duration
}

func NewTokenManager(secret []byte, issuer string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{
		secret:     secret,
		issuer:     issuer,
		accessTTL:  accessTTL,
		RefreshTTL: refreshTTL,
	}
}

func (m *TokenManager) issue(
	kind string,
	userID uuid.UUID,
	ttl time.Duration,
	jti string,
) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Kind:   kind,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        jti,
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *TokenManager) IssueAccess(userID uuid.UUID, jti string) (string, error) {
	return m.issue(tokenKindAcess, userID, m.accessTTL, jti)
}

func (m *TokenManager) IssueRefresh(userID uuid.UUID, jti string) (string, error) {
	return m.issue(tokenKindRefresh, userID, m.RefreshTTL, jti)
}

func (m *TokenManager) Parse(raw, wantKind string) (*Claims, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(t *jwt.Token) (any, error) {
			return m.secret, nil
		},
		// jwt.WithValidMethods([]string{jwt.SigningMethodES256.Alg()}),
		// jwt.WithIssuer(m.issuer),
		// jwt.WithExpirationRequired(),
		// jwt.WithLeeway(30*time.Second),  //TODO: из за чегото из этих не работало
	)

	if err != nil {
		return nil, err
	}

	if !tok.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}

	if claims.Kind != wantKind {
		return nil, jwt.ErrTokenInvalidClaims
	}

	return claims, nil
}
