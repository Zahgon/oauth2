package models

import (
	"net/url"
	"time"

	"github.com/go-oauth2/oauth2/v4"
)

// NewToken create to token model instance
func NewToken() *Token { _ = "STUB: not implemented"; return nil }

// Token token model
type Token struct {
	ClientID            string        `bson:"ClientID"`
	UserID              string        `bson:"UserID"`
	RedirectURI         string        `bson:"RedirectURI"`
	Scope               string        `bson:"Scope"`
	Code                string        `bson:"Code"`
	CodeChallenge       string        `bson:"CodeChallenge"`
	CodeChallengeMethod string        `bson:"CodeChallengeMethod"`
	CodeCreateAt        time.Time     `bson:"CodeCreateAt"`
	CodeExpiresIn       time.Duration `bson:"CodeExpiresIn"`
	Access              string        `bson:"Access"`
	AccessCreateAt      time.Time     `bson:"AccessCreateAt"`
	AccessExpiresIn     time.Duration `bson:"AccessExpiresIn"`
	Refresh             string        `bson:"Refresh"`
	RefreshCreateAt     time.Time     `bson:"RefreshCreateAt"`
	RefreshExpiresIn    time.Duration `bson:"RefreshExpiresIn"`
	Extension           url.Values    `bson:"Extension"`
}

// New create to token model instance
func (t *Token) New() oauth2.TokenInfo {
	_ = "STUB: not implemented"

	// GetClientID the client id
	return *new(oauth2.TokenInfo)
}

func (t *Token) GetClientID() string {
	_ = "STUB: not implemented"

	// SetClientID the client id
	return ""
}

func (t *Token) SetClientID(clientID string) { _ = "STUB: not implemented"; return }

// GetUserID the user id
func (t *Token) GetUserID() string {
	_ = "STUB: not implemented"

	// SetUserID the user id
	return ""
}

func (t *Token) SetUserID(userID string) {
	_ = "STUB: not implemented"

	// GetRedirectURI redirect URI
	return
}

func (t *Token) GetRedirectURI() string { _ = "STUB: not implemented"; return "" }

// SetRedirectURI redirect URI
func (t *Token) SetRedirectURI(redirectURI string) { _ = "STUB: not implemented"; return }

// GetScope get scope of authorization
func (t *Token) GetScope() string {
	_ = "STUB: not implemented"

	// SetScope get scope of authorization
	return ""
}

func (t *Token) SetScope(scope string) {
	_ = "STUB: not implemented"

	// GetCode authorization code
	return
}

func (t *Token) GetCode() string {
	_ = "STUB: not implemented"

	// SetCode authorization code
	return ""
}

func (t *Token) SetCode(code string) {
	_ = "STUB: not implemented"

	// GetCodeCreateAt create Time
	return
}

func (t *Token) GetCodeCreateAt() time.Time {
	_ = "STUB: not implemented"
	return *

	// SetCodeCreateAt create Time
	new(time.Time)
}

func (t *Token) SetCodeCreateAt(createAt time.Time) { _ = "STUB: not implemented"; return }

// GetCodeExpiresIn the lifetime in seconds of the authorization code
func (t *Token) GetCodeExpiresIn() time.Duration {
	_ = "STUB: not implemented"
	return *

	// SetCodeExpiresIn the lifetime in seconds of the authorization code
	new(time.Duration)
}

func (t *Token) SetCodeExpiresIn(exp time.Duration) { _ = "STUB: not implemented"; return }

// GetCodeChallenge challenge code
func (t *Token) GetCodeChallenge() string { _ = "STUB: not implemented"; return "" }

// SetCodeChallenge challenge code
func (t *Token) SetCodeChallenge(code string) { _ = "STUB: not implemented"; return }

// GetCodeChallengeMethod challenge method
func (t *Token) GetCodeChallengeMethod() oauth2.CodeChallengeMethod {
	_ = "STUB: not implemented"
	return *new(oauth2.CodeChallengeMethod)
}

// SetCodeChallengeMethod challenge method
func (t *Token) SetCodeChallengeMethod(method oauth2.CodeChallengeMethod) {
	_ = "STUB: not implemented"
	return
}

// GetAccess access Token
func (t *Token) GetAccess() string {
	_ = "STUB: not implemented"

	// SetAccess access Token
	return ""
}

func (t *Token) SetAccess(access string) {
	_ = "STUB: not implemented"

	// GetAccessCreateAt create Time
	return
}

func (t *Token) GetAccessCreateAt() time.Time {
	_ = "STUB: not implemented"
	return *

	// SetAccessCreateAt create Time
	new(time.Time)
}

func (t *Token) SetAccessCreateAt(createAt time.Time) { _ = "STUB: not implemented"; return }

// GetAccessExpiresIn the lifetime in seconds of the access token
func (t *Token) GetAccessExpiresIn() time.Duration {
	_ = "STUB: not implemented"
	return *

	// SetAccessExpiresIn the lifetime in seconds of the access token
	new(time.Duration)
}

func (t *Token) SetAccessExpiresIn(exp time.Duration) { _ = "STUB: not implemented"; return }

// GetRefresh refresh Token
func (t *Token) GetRefresh() string {
	_ = "STUB: not implemented"

	// SetRefresh refresh Token
	return ""
}

func (t *Token) SetRefresh(refresh string) { _ = "STUB: not implemented"; return }

// GetRefreshCreateAt create Time
func (t *Token) GetRefreshCreateAt() time.Time {
	_ = "STUB: not implemented"
	return *

	// SetRefreshCreateAt create Time
	new(time.Time)
}

func (t *Token) SetRefreshCreateAt(createAt time.Time) { _ = "STUB: not implemented"; return }

// GetRefreshExpiresIn the lifetime in seconds of the refresh token
func (t *Token) GetRefreshExpiresIn() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// SetRefreshExpiresIn the lifetime in seconds of the refresh token
func (t *Token) SetRefreshExpiresIn(exp time.Duration) { _ = "STUB: not implemented"; return }

// GetExtension extension of token
func (t *Token) GetExtension() url.Values {
	_ = "STUB: not implemented"

	// SetExtension set extension of token
	return *new(url.Values)
}

func (t *Token) SetExtension(e url.Values) { _ = "STUB: not implemented"; return }
