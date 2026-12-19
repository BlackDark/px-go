package auth

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestChooseScheme(t *testing.T) {
	scheme, _, ok := ChooseScheme("ANYSAFE", []string{"Basic realm=px", "NTLM"})
	if !ok || scheme != "NTLM" {
		t.Fatalf("unexpected scheme %q ok=%v", scheme, ok)
	}
}

func TestBasicSession(t *testing.T) {
	s := &BasicSession{Credentials: Credentials{Username: "user", Password: "pass"}}
	header, done, err := s.Token(context.Background(), httptestReq(t), "")
	if err != nil || !done || !strings.HasPrefix(header, "Basic ") {
		t.Fatalf("unexpected result header=%q done=%v err=%v", header, done, err)
	}
}

func TestDigestSession(t *testing.T) {
	s := &DigestSession{Credentials: Credentials{Username: "user", Password: "pass"}}
	header, done, err := s.Token(context.Background(), httptestReq(t), `realm="Corp, Inc.", nonce="abc", algorithm=MD5, qop="auth-int, auth"`)
	if err != nil || !done || !strings.HasPrefix(header, "Digest ") {
		t.Fatalf("unexpected result header=%q done=%v err=%v", header, done, err)
	}
	params := ParseDigestParams(header)
	if params["username"] != "user" {
		t.Fatalf("unexpected username %q in %q", params["username"], header)
	}
	if params["realm"] != "Corp, Inc." {
		t.Fatalf("comma inside quoted realm corrupted: got %q", params["realm"])
	}
	if params["qop"] != "auth" {
		t.Fatalf("expected qop=auth, got %q", params["qop"])
	}
}

func TestProxySPN(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"proxy.corp.local:8080", "HTTP/proxy.corp.local"},
		{"http://proxy.corp.local:8080", "HTTP/proxy.corp.local"},
		{"PROXY proxy.corp.local:3128", "HTTP/proxy.corp.local"},
		{"proxy.corp.local", "HTTP/proxy.corp.local"},
		{"[::1]:8080", "HTTP/::1"},
		{"", ""},
	} {
		if got := proxySPN(tc.in); got != tc.want {
			t.Fatalf("proxySPN(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

func TestNTLMSessionInitialMessage(t *testing.T) {
	s := &NTLMSession{Credentials: Credentials{Username: `DOMAIN\user`, Password: "pass"}}
	header, done, err := s.Token(context.Background(), httptestReq(t), "")
	if err != nil || done || !strings.HasPrefix(header, "NTLM ") {
		t.Fatalf("unexpected result header=%q done=%v err=%v", header, done, err)
	}
}

func httptestReq(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://example.com/resource", nil)
	if err != nil {
		t.Fatal(err)
	}
	return req
}
