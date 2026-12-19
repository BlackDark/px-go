package auth

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
)

type DigestSession struct {
	Credentials Credentials
	nc          int
}

func (s *DigestSession) Scheme() string { return "DIGEST" }

func (s *DigestSession) Close() error { return nil }

func (s *DigestSession) Token(_ context.Context, req *http.Request, challenge string) (string, bool, error) {
	params := ParseDigestParams(challenge)
	s.nc++
	uri := RequestURI(req)
	cnonce := randomHex(8)
	nc := fmt.Sprintf("%08x", s.nc)
	realm := params["realm"]
	nonce := params["nonce"]
	qop := chooseQOP(params["qop"])
	algorithm := params["algorithm"]
	if algorithm == "" {
		algorithm = "MD5"
	}
	ha1 := md5Hex(s.Credentials.Username + ":" + realm + ":" + s.Credentials.Password)
	ha2 := md5Hex(req.Method + ":" + uri)
	var response string
	if qop == "" {
		response = md5Hex(ha1 + ":" + nonce + ":" + ha2)
	} else {
		response = md5Hex(ha1 + ":" + nonce + ":" + nc + ":" + cnonce + ":" + qop + ":" + ha2)
	}
	parts := []string{
		fmt.Sprintf(`username="%s"`, s.Credentials.Username),
		fmt.Sprintf(`realm="%s"`, realm),
		fmt.Sprintf(`nonce="%s"`, nonce),
		fmt.Sprintf(`uri="%s"`, uri),
		fmt.Sprintf(`response="%s"`, response),
		fmt.Sprintf(`algorithm=%s`, algorithm),
	}
	if opaque := params["opaque"]; opaque != "" {
		parts = append(parts, fmt.Sprintf(`opaque="%s"`, opaque))
	}
	if qop != "" {
		parts = append(parts,
			fmt.Sprintf("qop=%s", qop),
			fmt.Sprintf("nc=%s", nc),
			fmt.Sprintf(`cnonce="%s"`, cnonce),
		)
	}
	return "Digest " + strings.Join(parts, ", "), true, nil
}

// ParseDigestParams parses comma-separated HTTP Digest key=value parameters,
// respecting commas inside double-quoted strings.
func ParseDigestParams(header string) map[string]string {
	s := strings.TrimSpace(header)
	if len(s) >= len("digest") && strings.EqualFold(s[:len("digest")], "digest") {
		if len(s) == len("digest") || s[len("digest")] == ' ' || s[len("digest")] == '\t' {
			s = strings.TrimSpace(s[len("digest"):])
		}
	}
	out := map[string]string{}
	for len(s) > 0 {
		s = strings.TrimLeft(s, " \t,")
		if s == "" {
			break
		}
		eq := strings.IndexByte(s, '=')
		if eq < 0 {
			break
		}
		key := strings.ToLower(strings.TrimSpace(s[:eq]))
		s = strings.TrimLeft(s[eq+1:], " \t")
		var val string
		if len(s) > 0 && s[0] == '"' {
			s = s[1:]
			var b strings.Builder
			for len(s) > 0 {
				if s[0] == '\\' && len(s) > 1 {
					b.WriteByte(s[1])
					s = s[2:]
					continue
				}
				if s[0] == '"' {
					s = s[1:]
					break
				}
				b.WriteByte(s[0])
				s = s[1:]
			}
			val = b.String()
		} else {
			if comma := strings.IndexByte(s, ','); comma >= 0 {
				val = strings.TrimSpace(s[:comma])
				s = s[comma+1:]
			} else {
				val = strings.TrimSpace(s)
				s = ""
			}
		}
		if key != "" {
			out[key] = val
		}
	}
	return out
}

func chooseQOP(raw string) string {
	var first string
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if first == "" {
			first = p
		}
		if strings.EqualFold(p, "auth") {
			return "auth"
		}
	}
	return first
}

func md5Hex(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func randomHex(size int) string {
	buf := make([]byte, size)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
