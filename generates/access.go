package generates

import (
	"context"

	"github.com/go-oauth2/oauth2/v4"
)

// NewAccessGenerate create to generate the access token instance
func NewAccessGenerate() *AccessGenerate { _ = "STUB: not implemented"; return nil }

// AccessGenerate generate the access token
type AccessGenerate struct {
}

// Token based on the UUID generated token
func (ag *AccessGenerate) Token(ctx context.Context, data *oauth2.GenerateBasic, isGenRefresh bool) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}
