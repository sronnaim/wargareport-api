package jwt

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/sronnaim/wargareport-api/internal/apierror"
)

type JWTManager struct {
	issuer   string
	secret   string
	duration time.Duration
}

func NewJWTManager(issuer, secret string, dur time.Duration) JWTManager {
	return JWTManager{
		issuer:   issuer,
		secret:   secret,
		duration: dur,
	}
}

type Claims struct {
	jwt.RegisteredClaims
	Role string `json:"role"`
}

func (m JWTManager) NewClaims(id, role string) Claims {
	return Claims{
		Subject:   id,
		Role:      role,
		Issuer:    m.issuer,
		ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(m.duration)),
	}
}

func (m JWTManager) GenJWT(c Claims) (string, error) {
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, c)

	signed, err := token.SignedString([]byte(m.secret))

	if err != nil {
		return "", fmt.Errorf("error signing JWT: %s", err.Error())
	}

	return signed, nil
}

func (m JWTManager) VerifyJWT(t string) (c Claims, err error) {
	_, err = jwtlib.ParseWithClaims(t, &c,
		func(t *jwtlib.Token) (any, error) {
			return []byte(m.secret), nil
		},
		jwt.WithValidMethods([]string{jwtlib.SigningMethodHS256.Name}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrSignatureInvalid) {
			log.Println("invalid JWT signing method")
			return c, apierror.ErrInternalError
		}

		return c, apierror.ErrUnauthenticated
	}

	return
}
