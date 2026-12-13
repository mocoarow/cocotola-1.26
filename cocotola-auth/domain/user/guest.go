package user

import "strings"

const guestLoginIDPrefix = "guest@@"

// NewGuestLoginID returns the login ID for a guest user in the given organization.
func NewGuestLoginID(organizationName string) string {
	return guestLoginIDPrefix + organizationName
}

// IsGuestLoginID reports whether the login ID belongs to a guest user.
func IsGuestLoginID(loginID string) bool {
	return strings.HasPrefix(loginID, guestLoginIDPrefix)
}

// NewGuestUserName returns the display name for a guest user in the given organization.
func NewGuestUserName(organizationName string) string {
	return "Guest(" + organizationName + ")"
}
