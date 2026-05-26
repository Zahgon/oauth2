package generates

import (
	"context"

	"github.com/go-oauth2/oauth2/v4"
	"github.com/golang-jwt/jwt/v5"
)

// JWTAccessClaims jwt claims
type JWTAccessClaims struct {
	jwt.RegisteredClaims
}

// Valid claims verification
func (a *JWTAccessClaims) Valid() error { _ = "STUB: not implemented"; return nil }

// NewJWTAccessGenerate create to generate the jwt access token instance
func NewJWTAccessGenerate(kid string, key []byte, method jwt.SigningMethod) *JWTAccessGenerate {
	_ = "STUB: not implemented"
	return nil
}

// JWTAccessGenerate generate the jwt access token
type JWTAccessGenerate struct {
	SignedKeyID  string
	SignedKey    []byte
	SignedMethod jwt.SigningMethod
}

// Token based on the UUID generated token
func (a *JWTAccessGenerate) Token(ctx context.Context, data *oauth2.GenerateBasic, isGenRefresh bool) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func (a *JWTAccessGenerate) isEs() bool { _ = "STUB: not implemented"; return false }

func (a *JWTAccessGenerate) isRsOrPS() bool { _ = "STUB: not implemented"; return false }

func (a *JWTAccessGenerate) isHs() bool { _ = "STUB: not implemented"; return false }

func (a *JWTAccessGenerate) isEd() bool { _ = "STUB: not implemented"; return false }
