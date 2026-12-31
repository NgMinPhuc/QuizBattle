// Package domain holds pure realtime gateway rules, models and sentinel errors.
// Architectural role: domain layer. It never imports HTTP, gRPC, databases, Redis or external SDKs.
package domain

import "errors"

// Sentinel errors returned by domain and usecase layers; delivery maps them to transport codes.
var (
	// ErrUnauthenticated indicates missing or invalid app credentials.
	ErrUnauthenticated = errors.New("unauthenticated")
	// ErrChannelNotAllowed indicates the app does not own the requested channel.
	ErrChannelNotAllowed = errors.New("channel not allowed")
	// ErrPermissionDenied indicates the user is not allowed to publish to the channel.
	ErrPermissionDenied = errors.New("permission denied")
	// ErrRateLimited indicates the caller or user exceeded the configured rate limit.
	ErrRateLimited = errors.New("rate limited")
	// ErrInvalidArgument indicates a malformed request field.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrUnimplemented indicates a feature that is not enabled yet.
	ErrUnimplemented = errors.New("unimplemented")
	// ErrUnavailable indicates a downstream realtime dependency is unreachable.
	ErrUnavailable = errors.New("unavailable")
)
