package generates

import (
	"context"

	"github.com/go-oauth2/oauth2/v4"
)

// NewAuthorizeGenerate create to generate the authorize code instance
func NewAuthorizeGenerate() *AuthorizeGenerate { _ = "STUB: not implemented"; return nil }

// AuthorizeGenerate generate the authorize code
type AuthorizeGenerate struct{}

// Token based on the UUID generated token
func (ag *AuthorizeGenerate) Token(ctx context.Context, data *oauth2.GenerateBasic) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
