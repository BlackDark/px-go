package clientauth

import (
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/BlackDark/px-go/internal/auth"
	"github.com/BlackDark/px-go/internal/config"
	keyring "github.com/zalando/go-keyring"
)

func (h *Handler) verifyDigest(r *http.Request, state *State, header string) bool {
	if state.DigestNonce == "" || time.Since(state.DigestIssuedAt) > 5*time.Minute {
		return false
	}
	params := auth.ParseDigestParams(header)
	if subtle.ConstantTimeCompare([]byte(params["nonce"]), []byte(state.DigestNonce)) != 1 {
		return false
	}
	if params["realm"] != "PxClient" {
		return false
	}
	user := params["username"]
	if user == "" {
		return false
	}
	if h.username != "" && !strings.EqualFold(user, h.username) {
		return false
	}
	password := h.password
	if h.username == "" {
		secret, err := keyring.Get(config.ClientServiceName, user)
		if err != nil {
			return false
		}
		password = secret
	}
	if password == "" {
		return false
	}
	uri := params["uri"]
	if uri == "" {
		return false
	}
	ha1 := md5Hex(user + ":PxClient:" + password)
	ha2 := md5Hex(r.Method + ":" + uri)
	var expected string
	switch qop := params["qop"]; qop {
	case "":
		expected = md5Hex(ha1 + ":" + state.DigestNonce + ":" + ha2)
	case "auth":
		nc, cnonce := params["nc"], params["cnonce"]
		if nc == "" || cnonce == "" {
			return false
		}
		expected = md5Hex(ha1 + ":" + state.DigestNonce + ":" + nc + ":" + cnonce + ":auth:" + ha2)
	default:
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(strings.ToLower(params["response"]))) == 1
}

func md5Hex(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}
