package clientauth

import (
	"context"
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/BlackDark/px-go/internal/auth"
	"github.com/BlackDark/px-go/internal/config"
	ntlm "github.com/bigkraig/go-ntlm/ntlm"
)

func newTestHandler(t *testing.T, authMode, user, pass string) *Handler {
	t.Helper()
	t.Setenv("PX_CLIENT_PASSWORD", pass)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(config.Client{
		Username: user,
		Auth:     authMode,
		NoSSPI:   true,
	}, logger)
}

func newReq(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://example.com/resource", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.RemoteAddr = "127.0.0.1:54321"
	return req
}

func TestBasicAuthAndMethodEnforcement(t *testing.T) {
	h := newTestHandler(t, "BASIC", "alice", "s3cr3t")
	state := &State{}

	// Missing credentials triggers challenge
	req := newReq(t)
	ok, headers, err := h.Authenticate(req, state)
	if err != nil || ok {
		t.Fatalf("expected challenge, got ok=%v err=%v", ok, err)
	}
	if !strings.HasPrefix(headers.Get("Proxy-Authenticate"), "Basic ") {
		t.Fatalf("unexpected challenge: %v", headers)
	}

	// Wrong password fails
	req.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("alice:wrong")))
	if ok, _, _ := h.Authenticate(req, state); ok {
		t.Fatal("expected wrong password to fail")
	}

	// Valid credentials succeed
	req.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("alice:s3cr3t")))
	if ok, _, err := h.Authenticate(req, state); err != nil || !ok {
		t.Fatalf("expected valid basic auth to succeed, got ok=%v err=%v", ok, err)
	}

	// Disallowed method (Basic sent when only ANYSAFE/DIGEST is configured) must be rejected
	safeHandler := newTestHandler(t, "ANYSAFE", "alice", "s3cr3t")
	if ok, _, _ := safeHandler.Authenticate(req, &State{}); ok {
		t.Fatal("ANYSAFE handler must reject Basic credentials")
	}
}

func TestDigestAuthRoundTrip(t *testing.T) {
	h := newTestHandler(t, "DIGEST", "alice", "s3cr3t")
	state := &State{}

	req := newReq(t)
	ok, headers, err := h.Authenticate(req, state)
	if err != nil || ok {
		t.Fatalf("expected digest challenge, got ok=%v err=%v", ok, err)
	}
	challenge := headers.Get("Proxy-Authenticate")
	if !strings.HasPrefix(challenge, "Digest ") {
		t.Fatalf("expected Digest challenge, got %q", challenge)
	}

	// Wrong password must fail
	badClient := &auth.DigestSession{Credentials: auth.Credentials{Username: "alice", Password: "wrong"}}
	badHeader, _, err := badClient.Token(context.Background(), req, challenge)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Proxy-Authorization", badHeader)
	if ok, _, _ := h.Authenticate(req, state); ok {
		t.Fatal("expected digest with wrong password to fail")
	}

	// Re-issue challenge since failed auth refreshed nonce
	ok, headers, _ = h.Authenticate(newReq(t), state)
	if ok {
		t.Fatal("expected challenge")
	}
	challenge = headers.Get("Proxy-Authenticate")

	// Valid password succeeds
	goodClient := &auth.DigestSession{Credentials: auth.Credentials{Username: "alice", Password: "s3cr3t"}}
	goodHeader, _, err := goodClient.Token(context.Background(), req, challenge)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Proxy-Authorization", goodHeader)
	if ok, _, err := h.Authenticate(req, state); err != nil || !ok {
		t.Fatalf("expected valid digest auth to succeed, got ok=%v err=%v", ok, err)
	}

	// Expired nonce must fail
	expiredState := &State{DigestNonce: state.DigestNonce, DigestIssuedAt: time.Now().Add(-10 * time.Minute)}
	if ok, _, _ := h.Authenticate(req, expiredState); ok {
		t.Fatal("expected expired digest nonce to fail")
	}
}

func TestNTLMAuthRoundTrip(t *testing.T) {
	h := newTestHandler(t, "NTLM", `CORP\alice`, "s3cr3t")
	state := &State{}

	client, err := ntlm.CreateClientSession(ntlm.Version2, ntlm.ConnectionOrientedMode)
	if err != nil {
		t.Fatal(err)
	}
	client.SetUserInfo("alice", "s3cr3t", "CORP")
	neg, err := client.GenerateNegotiateMessage()
	if err != nil {
		t.Fatal(err)
	}

	req1 := newReq(t)
	req1.Header.Set("Proxy-Authorization", "NTLM "+base64.StdEncoding.EncodeToString(neg.Bytes))
	ok, headers, err := h.Authenticate(req1, state)
	if err != nil || ok {
		t.Fatalf("expected NTLM Type 2 challenge, got ok=%v err=%v", ok, err)
	}
	challengeB64 := strings.TrimPrefix(headers.Get("Proxy-Authenticate"), "NTLM ")
	if challengeB64 == "" || challengeB64 == headers.Get("Proxy-Authenticate") {
		t.Fatalf("expected NTLM challenge header, got %q", headers.Get("Proxy-Authenticate"))
	}
	challengeBytes, err := base64.StdEncoding.DecodeString(challengeB64)
	if err != nil {
		t.Fatal(err)
	}
	challengeMsg, err := ntlm.ParseChallengeMessage(challengeBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.ProcessChallengeMessage(challengeMsg); err != nil {
		t.Fatal(err)
	}
	authMsg, err := client.GenerateAuthenticateMessage()
	if err != nil {
		t.Fatal(err)
	}

	req2 := newReq(t)
	req2.Header.Set("Proxy-Authorization", "NTLM "+base64.StdEncoding.EncodeToString(authMsg.Bytes()))
	ok, _, err = h.Authenticate(req2, state)
	if err != nil || !ok {
		t.Fatalf("expected NTLM Type 3 to succeed, got ok=%v err=%v", ok, err)
	}
}

func TestIssueNonceUniqueness(t *testing.T) {
	a := issueNonce("127.0.0.1:1234")
	b := issueNonce("127.0.0.1:1234")
	if a == b {
		t.Fatalf("expected distinct nonces, got identical %q", a)
	}
}
