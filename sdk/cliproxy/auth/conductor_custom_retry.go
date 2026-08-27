package auth

import (
	"net/http"
	"strings"
	"time"
)

const (
	cloudflareUnknownErrorStatus = 520
	transientUpstreamBackoffBase = time.Second
	transientUpstreamBackoffMax  = 10 * time.Second
)

func isTransientUpstreamStatus(statusCode int) bool {
	switch statusCode {
	case http.StatusRequestTimeout,
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout,
		cloudflareUnknownErrorStatus:
		return true
	default:
		return false
	}
}

func isRetryableTransientForbiddenError(err error, providers []string) bool {
	if statusCodeFromError(err) != http.StatusForbidden || !providersContain(providers, "codex") {
		return false
	}
	return !isDefinitiveForbiddenFailureMessage(err.Error())
}

func isTransientForbiddenResult(provider string, err *Error) bool {
	if statusCodeFromResult(err) != http.StatusForbidden {
		return false
	}
	return isTransientForbiddenForProvider(provider, errorMessageFromResult(err))
}

func isTransientForbiddenForProvider(provider, message string) bool {
	if !strings.EqualFold(strings.TrimSpace(provider), "codex") {
		return false
	}
	if isCloudflareChallengeErrorMessage(message) {
		return false
	}
	return !isDefinitiveForbiddenFailureMessage(message)
}

func errorMessageFromResult(err *Error) string {
	if err == nil {
		return ""
	}
	if err.Message != "" {
		return err.Message
	}
	return err.Error()
}

func providersContain(providers []string, provider string) bool {
	provider = strings.TrimSpace(provider)
	if provider == "" {
		return false
	}
	for _, candidate := range providers {
		if strings.EqualFold(strings.TrimSpace(candidate), provider) {
			return true
		}
	}
	return false
}

func isDefinitiveForbiddenFailureMessage(message string) bool {
	lower := strings.ToLower(strings.TrimSpace(message))
	if lower == "" {
		return false
	}
	patterns := [...]string{
		"insufficient_quota",
		"usage_limit_reached",
		"quota",
		"billing",
		"payment",
		"subscription",
		"not available for your plan",
		"not available for your account",
		"does not have access",
		"do not have access",
		"don't have access",
		"not authorized to access",
		"permission",
		"entitlement",
		"organization",
		"project",
	}
	for _, pattern := range patterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}
	return false
}

func transientUpstreamBackoff(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	wait := transientUpstreamBackoffBase
	for range attempt {
		if wait >= transientUpstreamBackoffMax/2 {
			return transientUpstreamBackoffMax
		}
		wait *= 2
	}
	if wait > transientUpstreamBackoffMax {
		return transientUpstreamBackoffMax
	}
	return wait
}
