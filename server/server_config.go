package server

import (
	"github.com/go-oauth2/oauth2/v4"
)

// SetTokenType token type
func (s *Server) SetTokenType(tokenType string) { _ = "STUB: not implemented"; return }

// SetAllowGetAccessRequest to allow GET requests for the token
func (s *Server) SetAllowGetAccessRequest(allow bool) { _ = "STUB: not implemented"; return }

// SetAllowedResponseType allow the authorization types
func (s *Server) SetAllowedResponseType(types ...oauth2.ResponseType) {
	_ = "STUB: not implemented"
	return
}

// SetAllowedGrantType allow the grant types
func (s *Server) SetAllowedGrantType(types ...oauth2.GrantType) { _ = "STUB: not implemented"; return }

// SetClientInfoHandler get client info from request
func (s *Server) SetClientInfoHandler(handler ClientInfoHandler) { _ = "STUB: not implemented"; return }

// SetClientAuthorizedHandler check the client allows to use this authorization grant type
func (s *Server) SetClientAuthorizedHandler(handler ClientAuthorizedHandler) {
	_ = "STUB: not implemented"
	return
}

// SetClientScopeHandler check the client allows to use scope
func (s *Server) SetClientScopeHandler(handler ClientScopeHandler) {
	_ = "STUB: not implemented"
	return
}

// SetUserAuthorizationHandler get user id from request authorization
func (s *Server) SetUserAuthorizationHandler(handler UserAuthorizationHandler) {
	_ = "STUB: not implemented"
	return
}

// SetPasswordAuthorizationHandler get user id from username and password
func (s *Server) SetPasswordAuthorizationHandler(handler PasswordAuthorizationHandler) {
	_ = "STUB: not implemented"
	return
}

// SetRefreshingScopeHandler check the scope of the refreshing token
func (s *Server) SetRefreshingScopeHandler(handler RefreshingScopeHandler) {
	_ = "STUB: not implemented"
	return
}

// SetRefreshingValidationHandler check if refresh_token is still valid. eg no revocation or other
func (s *Server) SetRefreshingValidationHandler(handler RefreshingValidationHandler) {
	_ = "STUB: not implemented"
	return
}

// SetResponseErrorHandler response error handling
func (s *Server) SetResponseErrorHandler(handler ResponseErrorHandler) {
	_ = "STUB: not implemented"
	return
}

// SetInternalErrorHandler internal error handling
func (s *Server) SetInternalErrorHandler(handler InternalErrorHandler) {
	_ = "STUB: not implemented"
	return
}

// SetPreRedirectErrorHandler sets the PreRedirectErrorHandler in current Server instance
func (s *Server) SetPreRedirectErrorHandler(handler PreRedirectErrorHandler) {
	_ = "STUB: not implemented"
	return
}

// SetExtensionFieldsHandler in response to the access token with the extension of the field
func (s *Server) SetExtensionFieldsHandler(handler ExtensionFieldsHandler) {
	_ = "STUB: not implemented"
	return
}

// SetAccessTokenExpHandler set expiration date for the access token
func (s *Server) SetAccessTokenExpHandler(handler AccessTokenExpHandler) {
	_ = "STUB: not implemented"
	return
}

// SetAuthorizeScopeHandler set scope for the access token
func (s *Server) SetAuthorizeScopeHandler(handler AuthorizeScopeHandler) {
	_ = "STUB: not implemented"
	return
}

// SetResponseTokenHandler response token handing
func (s *Server) SetResponseTokenHandler(handler ResponseTokenHandler) {
	_ = "STUB: not implemented"
	return
}

// SetRefreshTokenResolveHandler refresh token resolver
func (s *Server) SetRefreshTokenResolveHandler(handler RefreshTokenResolveHandler) {
	_ = "STUB: not implemented"
	return
}

// SetAccessTokenResolveHandler access token resolver
func (s *Server) SetAccessTokenResolveHandler(handler AccessTokenResolveHandler) {
	_ = "STUB: not implemented"
	return
}
