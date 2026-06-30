package http

import "errors"

var (
	// JWT errors
	ErrNoAuthorizationHeader           = errors.New("authorization header is not specified")
	ErrInvalidEncryptionAlgorithm      = errors.New("invalid encryption algorithm in the jwt header")
	ErrInvalidAuthorizationHeaderValue = errors.New("invalid authorization header value")
	ErrInvalidToken                    = errors.New("invalid access token")
)
