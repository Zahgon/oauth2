package store

import (
	"context"

	"github.com/go-oauth2/oauth2/v4"
	"github.com/tidwall/buntdb"
)

// NewMemoryTokenStore create a token store instance based on memory
func NewMemoryTokenStore() (oauth2.TokenStore, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenStore), nil
}

// NewFileTokenStore create a token store instance based on file
func NewFileTokenStore(filename string) (oauth2.TokenStore, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenStore), nil
}

// TokenStore token storage based on buntdb(https://github.com/tidwall/buntdb)
type TokenStore struct {
	db *buntdb.DB
}

// Create create and store the new token information
func (ts *TokenStore) Create(ctx context.Context, info oauth2.TokenInfo) error {
	_ = "STUB: not implemented"
	return nil
}

// remove key
func (ts *TokenStore) remove(key string) error { _ = "STUB: not implemented"; return nil }

// RemoveByCode use the authorization code to delete the token information
func (ts *TokenStore) RemoveByCode(ctx context.Context, code string) error {
	_ = "STUB: not implemented"
	return nil

	// RemoveByAccess use the access token to delete the token information
}

func (ts *TokenStore) RemoveByAccess(ctx context.Context, access string) error {
	_ = "STUB: not implemented"
	return nil

	// RemoveByRefresh use the refresh token to delete the token information
}

func (ts *TokenStore) RemoveByRefresh(ctx context.Context, refresh string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ts *TokenStore) getData(key string) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

func (ts *TokenStore) getBasicID(key string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// GetByCode use the authorization code for token information data
func (ts *TokenStore) GetByCode(ctx context.Context, code string) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *

	// GetByAccess use the access token for token information data
	new(oauth2.TokenInfo), nil
}

func (ts *TokenStore) GetByAccess(ctx context.Context, access string) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}

// GetByRefresh use the refresh token for token information data
func (ts *TokenStore) GetByRefresh(ctx context.Context, refresh string) (oauth2.TokenInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.TokenInfo), nil
}
