package store

import (
	"context"
	"sync"

	"github.com/go-oauth2/oauth2/v4"
)

// NewClientStore create client store
func NewClientStore() *ClientStore { _ = "STUB: not implemented"; return nil }

// ClientStore client information store
type ClientStore struct {
	sync.RWMutex
	data map[string]oauth2.ClientInfo
}

// GetByID according to the ID for the client information
func (cs *ClientStore) GetByID(ctx context.Context, id string) (oauth2.ClientInfo, error) {
	_ = "STUB: not implemented"
	return *new(oauth2.ClientInfo), nil
}

// Set set client information
func (cs *ClientStore) Set(id string, cli oauth2.ClientInfo) (err error) {
	_ = "STUB: not implemented"
	return nil
}
