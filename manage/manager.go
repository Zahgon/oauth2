package manage

import (
	"context"
	"time"

	"github.com/go-oauth2/oauth2/v4"
)

// NewDefaultManager create to default authorization management instance
func NewDefaultManager() *Manager {
	_ = "STUB: not implemented"

	// default implementation
	return nil
}

// NewManager create to authorization management instance
func NewManager() *Manager { _ = "STUB: not implemented"; return nil }

// Manager provide authorization management
type Manager struct {
	codeExp           time.Duration
	gtcfg             map[oauth2.GrantType]*Config
	rcfg              *RefreshingConfig
	validateURI       ValidateURIHandler
	extractExtension  ExtractExtensionHandler
	authorizeGenerate oauth2.AuthorizeGenerate
	accessGenerate    oauth2.AccessGenerate
	tokenStore        oauth2.TokenStore
	clientStore       oauth2.ClientStore
}

// get grant type config
func (m *Manager) grantConfig(gt oauth2.GrantType) *Config { _ = "STUB: not implemented"; return nil }

// SetAuthorizeCodeExp set the authorization code expiration time
func (m *Manager) SetAuthorizeCodeExp(exp time.Duration) {
	_ = "STUB: not implemented"

	// SetAuthorizeCodeTokenCfg set the authorization code grant token config
	return
}

func (m *Manager) SetAuthorizeCodeTokenCfg(cfg *Config) { _ = "STUB: not implemented"; return }

// SetImplicitTokenCfg set the implicit grant token config
func (m *Manager) SetImplicitTokenCfg(cfg *Config) { _ = "STUB: not implemented"; return }

// SetPasswordTokenCfg set the password grant token config
func (m *Manager) SetPasswordTokenCfg(cfg *Config) { _ = "STUB: not implemented"; return }

// SetClientTokenCfg set the client grant token config
func (m *Manager) SetClientTokenCfg(cfg *Config) { _ = "STUB: not implemented"; return }

// SetRefreshTokenCfg set the refreshing token config
func (m *Manager) SetRefreshTokenCfg(cfg *RefreshingConfig) {
	_ = "STUB: not implemented"

	// SetValidateURIHandler set the validates that RedirectURI is contained in baseURI
	return
}

func (m *Manager) SetValidateURIHandler(handler ValidateURIHandler) {
	_ = "STUB: not implemented"
	return

	// SetExtractExtensionHandler set the token extension extractor
}

func (m *Manager) SetExtractExtensionHandler(handler ExtractExtensionHandler) {
	_ = "STUB: not implemented"
	return
}

// MapAuthorizeGenerate mapping the authorize code generate interface
func (m *Manager) MapAuthorizeGenerate(gen oauth2.AuthorizeGenerate) {
	_ = "STUB: not implemented"
	return
}

// MapAccessGenerate mapping the access token generate interface
func (m *Manager) MapAccessGenerate(gen oauth2.AccessGenerate) { _ = "STUB: not implemented"; return }

// MapClientStorage mapping the client store interface
func (m *Manager) MapClientStorage(stor oauth2.ClientStore) { _ = "STUB: not implemented"; return }

// MustClientStorage mandatory mapping the client store interface
func (m *Manager) MustClientStorage(stor oauth2.ClientStore, err error) {
	_ = "STUB: not implemented"
	return
}

// MapTokenStorage mapping the token store interface
func (m *Manager) MapTokenStorage(stor oauth2.TokenStore) { _ = "STUB: not implemented"; return }

// MustTokenStorage mandatory mapping the token store interface
func (m *Manager) MustTokenStorage(stor oauth2.TokenStore, err error) {
	_ = "STUB: not implemented"
	return
}

// GetClient get the client information
func (m *Manager) GetClient(ctx context.Context, clientID string) (cli oauth2.ClientInfo, err error) {
	_ = "STUB: not implemented"
	return *new(oauth2.ClientInfo), nil
}

// GenerateAuthToken generate the authorization token(code)
func (m *Manager) GenerateAuthToken(ctx context.Context, rt oauth2.ResponseType, tgr *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

// set access token expires

// get authorization code data
func (m *Manager) getAuthorizationCode(ctx context.Context, code string) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

// delete authorization code data
func (m *Manager) delAuthorizationCode(ctx context.Context, code string) error {
	_ = "STUB: not implemented"
	return nil
}

// get and delete authorization code data
func (m *Manager) getAndDelAuthorizationCode(ctx context.Context, tgr *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

func (m *Manager) validateCodeChallenge(ti oauth2.TokenInfo, ver string) error {
	_ = "STUB: not implemented"
	return nil

	// early return
}

// GenerateAccessToken generate the access token
func (m *Manager) GenerateAccessToken(ctx context.Context, gt oauth2.GrantType, tgr *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

// set access token expires

// RefreshAccessToken refreshing an access token
func (m *Manager) RefreshAccessToken(ctx context.Context, tgr *oauth2.TokenGenerateRequest) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

// remove the old access token

// remove the old refresh token

// RemoveAccessToken use the access token to delete the token information
func (m *Manager) RemoveAccessToken(ctx context.Context, access string) error {
	_ = "STUB: not implemented"
	return nil
}

// RemoveRefreshToken use the refresh token to delete the token information
func (m *Manager) RemoveRefreshToken(ctx context.Context, refresh string) error {
	_ = "STUB: not implemented"
	return nil
}

// LoadAccessToken according to the access token for corresponding token information
func (m *Manager) LoadAccessToken(ctx context.Context, access string) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

// LoadRefreshToken according to the refresh token for corresponding token information
func (m *Manager) LoadRefreshToken(ctx context.Context, refresh string) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

// refresh token set to not expire
