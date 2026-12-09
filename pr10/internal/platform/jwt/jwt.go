package jwt

import (
	"errors"
	"strconv"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

// Claims — полезная нагрузка токенов (access и refresh различаются полем typ).
type Claims struct {
	jwtlib.RegisteredClaims
	Email string `json:"email"`
	Role  string `json:"role"`
	Typ   string `json:"typ"` // "access" | "refresh"
}

type HS256 struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewHS256(secret []byte, accessTTL, refreshTTL time.Duration) *HS256 {
	return &HS256{secret: secret, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (h *HS256) SignAccess(userID int64, email, role string) (string, error) {
	return h.sign(userID, email, role, "access", h.accessTTL)
}

func (h *HS256) SignRefresh(userID int64, email, role string) (string, error) {
	return h.sign(userID, email, role, "refresh", h.refreshTTL)
}

func (h *HS256) sign(userID int64, email, role, typ string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwtlib.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)),
			Issuer:    "pz10-auth",
			Audience:  jwtlib.ClaimStrings{"pz10-clients"},
		},
		Email: email,
		Role:  role,
		Typ:   typ,
	}
	return jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims).SignedString(h.secret)
}

func (h *HS256) Parse(tokenStr string, wantTyp string) (*Claims, error) {
	claims := &Claims{}
	t, err := jwtlib.ParseWithClaims(tokenStr, claims, func(t *jwtlib.Token) (any, error) {
		return h.secret, nil
	}, jwtlib.WithValidMethods([]string{"HS256"}),
		jwtlib.WithAudience("pz10-clients"),
		jwtlib.WithIssuer("pz10-auth"),
	)
	if err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, errors.New("invalid token")
	}
	if wantTyp != "" && claims.Typ != wantTyp {
		return nil, errors.New("unexpected token type")
	}
	return claims, nil
}
