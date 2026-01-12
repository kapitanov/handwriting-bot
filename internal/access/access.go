package access

import (
	"strconv"
	"strings"
)

// Checker checks access to telegram chats.
type Checker interface {
	// CheckAccess checks access to telegram chat and returns true if access is granted.
	CheckAccess(id int64, username string) bool
}

// New creates new access provider.
// Input string must be a list of telegram user ids and usernames separated by commas, spaces or semicolons.
func New(s string) Checker {
	ap := &checkerImpl{
		ids:       make(map[int64]struct{}),
		usernames: make(map[string]struct{}),
	}

	fieldFunc := func(r rune) bool {
		return r == ',' || r == ';' || r == ' '
	}

	for _, username := range strings.FieldsFunc(s, fieldFunc) {
		username = strings.TrimSpace(username)

		id, err := strconv.ParseInt(username, 10, 64)
		if err == nil {
			ap.ids[id] = struct{}{}
		} else {
			username = strings.TrimPrefix(username, "@")
			ap.usernames[username] = struct{}{}
		}
	}

	if len(ap.ids) == 0 && len(ap.usernames) == 0 {
		return &noOpCheckerImpl{}
	}

	return ap
}

type checkerImpl struct {
	ids       map[int64]struct{}
	usernames map[string]struct{}
}

// CheckAccess checks access to telegram chat and returns true if access is granted.
func (ap *checkerImpl) CheckAccess(id int64, username string) bool {
	if _, ok := ap.ids[id]; ok {
		return true
	}

	if _, ok := ap.usernames[username]; ok {
		return true
	}

	return false
}

type noOpCheckerImpl struct{}

// CheckAccess checks access to telegram chat and returns true if access is granted.
func (*noOpCheckerImpl) CheckAccess(_ int64, _ string) bool { return true }
