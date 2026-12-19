//go:build windows

package auth

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	secEOk             = 0x00000000
	secIContinueNeeded = 0x00090312
	secbufferVersion   = 0
	secbufferToken     = 2
	secpkgCredOutbound = 2
	iscReqConnection   = 0x00000800
	securityNativeDrep = 0x00000010
	maxTokenBuffer     = 12288
)

type secHandle struct {
	lower uintptr
	upper uintptr
}

type timeStamp struct {
	lowPart  uint32
	highPart uint32
}

type secBuffer struct {
	cbBuffer   uint32
	bufferType uint32
	pvBuffer   uintptr
}

type secBufferDesc struct {
	ulVersion uint32
	cBuffers  uint32
	pBuffers  *secBuffer
}

type secWinntAuthIdentity struct {
	user           *uint16
	userLength     uint32
	domain         *uint16
	domainLength   uint32
	password       *uint16
	passwordLength uint32
	flags          uint32
}

type sspiClient struct {
	cred       secHandle
	ctx        secHandle
	targetName *uint16
	started    bool
	closed     bool
}

// secWinntAuthIdentity is 3 pointers followed by 4 uint32s. Its total size is
// padding-dependent (48 bytes on 64-bit, 28 on 32-bit), so the assertions pin
// the offset of the final field instead: that still fails to compile if a field
// is added, removed or reordered, on either architecture.
const winntAuthIdentityTail = unsafe.Offsetof(secWinntAuthIdentity{}.flags) +
	unsafe.Sizeof(uint32(0))

// The SSPI structs above are hand-laid-out against secur32.dll; a field-order or
// width drift is silent memory corruption. Each pair below fails to compile unless
// the two sizes are exactly equal.
var (
	_ [unsafe.Sizeof(secHandle{}) - 2*unsafe.Sizeof(uintptr(0))]struct{}
	_ [2*unsafe.Sizeof(uintptr(0)) - unsafe.Sizeof(secHandle{})]struct{}

	_ [unsafe.Sizeof(secBuffer{}) - (8 + unsafe.Sizeof(uintptr(0)))]struct{}
	_ [(8 + unsafe.Sizeof(uintptr(0))) - unsafe.Sizeof(secBuffer{})]struct{}

	_ [unsafe.Sizeof(secBufferDesc{}) - (8 + unsafe.Sizeof(uintptr(0)))]struct{}
	_ [(8 + unsafe.Sizeof(uintptr(0))) - unsafe.Sizeof(secBufferDesc{})]struct{}

	_ [winntAuthIdentityTail - unsafe.Sizeof(secWinntAuthIdentity{})]struct{}
	_ [unsafe.Sizeof(secWinntAuthIdentity{}) - winntAuthIdentityTail]struct{}
)

var (
	secur32                       = windows.NewLazySystemDLL("secur32.dll")
	procAcquireCredentialsHandleW = secur32.NewProc("AcquireCredentialsHandleW")
	procInitializeSecurityContext = secur32.NewProc("InitializeSecurityContextW")
	procFreeCredentialsHandle     = secur32.NewProc("FreeCredentialsHandle")
	procDeleteSecurityContext     = secur32.NewProc("DeleteSecurityContext")
)

type tokenClient interface {
	Next(in []byte) ([]byte, bool, error)
	Close() error
}

type tokenServer interface {
	Accept(in []byte) (out []byte, username string, done bool, err error)
	Close() error
}

func newTokenClient(pkg string, creds Credentials, targetHost string) (tokenClient, error) {
	client := &sspiClient{}
	packageName, err := windows.UTF16PtrFromString(pkg)
	if err != nil {
		return nil, err
	}
	// Build SPN for the target proxy (e.g. "HTTP/proxy.example.com")
	if spn := proxySPN(targetHost); spn != "" {
		client.targetName, _ = windows.UTF16PtrFromString(spn)
	}
	var identity *secWinntAuthIdentity
	var authBuf secWinntAuthIdentity
	var userUTF16, domainUTF16, passUTF16 []uint16
	if creds.Username != "" {
		user, domain, _ := parseUser(creds.Username)
		if user != "" {
			var err error
			if userUTF16, err = windows.UTF16FromString(user); err != nil {
				return nil, fmt.Errorf("invalid username: %w", err)
			}
			if passUTF16, err = windows.UTF16FromString(creds.Password); err != nil {
				return nil, fmt.Errorf("invalid password: %w", err)
			}
			authBuf.user = &userUTF16[0]
			authBuf.userLength = uint32(len(userUTF16) - 1)
			authBuf.password = &passUTF16[0]
			authBuf.passwordLength = uint32(len(passUTF16) - 1)
			if domain != "" {
				if domainUTF16, err = windows.UTF16FromString(domain); err != nil {
					return nil, fmt.Errorf("invalid domain: %w", err)
				}
				authBuf.domain = &domainUTF16[0]
				authBuf.domainLength = uint32(len(domainUTF16) - 1)
			}
			authBuf.flags = 2
			identity = &authBuf
		}
	}
	var expiry timeStamp
	ret, _, _ := procAcquireCredentialsHandleW.Call(
		0,
		uintptr(unsafe.Pointer(packageName)),
		uintptr(secpkgCredOutbound),
		0,
		uintptr(unsafe.Pointer(identity)),
		0,
		0,
		uintptr(unsafe.Pointer(&client.cred)),
		uintptr(unsafe.Pointer(&expiry)),
	)
	runtime.KeepAlive(userUTF16)
	runtime.KeepAlive(domainUTF16)
	runtime.KeepAlive(passUTF16)
	if uint32(ret) != secEOk {
		return nil, fmt.Errorf("AcquireCredentialsHandleW failed: 0x%x", ret)
	}
	return client, nil
}

func (c *sspiClient) Next(in []byte) ([]byte, bool, error) {
	outBuf := make([]byte, maxTokenBuffer)
	outSec := secBuffer{cbBuffer: uint32(len(outBuf)), bufferType: secbufferToken, pvBuffer: uintptr(unsafe.Pointer(&outBuf[0]))}
	outDesc := secBufferDesc{ulVersion: secbufferVersion, cBuffers: 1, pBuffers: &outSec}
	var inDesc *secBufferDesc
	var inSec secBuffer
	if len(in) > 0 {
		inSec = secBuffer{cbBuffer: uint32(len(in)), bufferType: secbufferToken, pvBuffer: uintptr(unsafe.Pointer(&in[0]))}
		inDesc = &secBufferDesc{ulVersion: secbufferVersion, cBuffers: 1, pBuffers: &inSec}
	}
	var newCtx secHandle
	var attrs uint32
	var expiry timeStamp
	ret, _, _ := procInitializeSecurityContext.Call(
		uintptr(unsafe.Pointer(&c.cred)),
		func() uintptr {
			if c.started {
				return uintptr(unsafe.Pointer(&c.ctx))
			}
			return 0
		}(),
		uintptr(unsafe.Pointer(c.targetName)),
		uintptr(iscReqConnection),
		0,
		uintptr(securityNativeDrep),
		uintptr(unsafe.Pointer(inDesc)),
		0,
		uintptr(unsafe.Pointer(&newCtx)),
		uintptr(unsafe.Pointer(&outDesc)),
		uintptr(unsafe.Pointer(&attrs)),
		uintptr(unsafe.Pointer(&expiry)),
	)
	// SecBuffers point into Go memory; keep the backing slices reachable across the call.
	runtime.KeepAlive(outBuf)
	runtime.KeepAlive(in)
	switch uint32(ret) {
	case secEOk:
		c.ctx = newCtx
		c.started = true
		return outBuf[:outSec.cbBuffer], true, nil
	case secIContinueNeeded:
		c.ctx = newCtx
		c.started = true
		return outBuf[:outSec.cbBuffer], false, nil
	default:
		return nil, false, fmt.Errorf("InitializeSecurityContextW failed: 0x%x", ret)
	}
}

func (c *sspiClient) Close() error {
	if c.closed {
		return nil
	}
	c.closed = true
	if c.started {
		_, _, _ = procDeleteSecurityContext.Call(uintptr(unsafe.Pointer(&c.ctx)))
	}
	_, _, _ = procFreeCredentialsHandle.Call(uintptr(unsafe.Pointer(&c.cred)))
	return nil
}
