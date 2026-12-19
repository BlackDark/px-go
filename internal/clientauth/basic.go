package clientauth

import (
	"crypto/subtle"
	"strings"

	"github.com/BlackDark/px-go/internal/config"
	keyring "github.com/zalando/go-keyring"
)

func (h *Handler) verifyBasic(raw string) bool {
	user, pass, ok := usernameFromBasic(raw)
	if !ok || user == "" {
		return false
	}
	if h.username != "" && !strings.EqualFold(user, h.username) {
		return false
	}
	if h.username != "" {
		return subtle.ConstantTimeCompare([]byte(pass), []byte(h.password)) == 1
	}
	secret, err := keyring.Get(config.ClientServiceName, user)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(pass), []byte(secret)) == 1
}
