// Copyright © 2022 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package graceful

import (
	"crypto/tls"
	"net/http"
	"time"
)

var (
	// DefaultCurvePreferences overrides the key exchange mechanisms of servers
	// that do not set tls.Config.CurvePreferences. It is nil, so that the
	// defaults of crypto/tls apply, which include hybrid post-quantum key
	// exchanges.
	//
	// Deprecated: Set tls.Config.CurvePreferences on the server instead.
	DefaultCurvePreferences []tls.CurveID

	// DefaultCipherSuites defines the recommended cipher suites for TLS 1.2. The
	// cipher suites of TLS 1.3 are not configurable.
	DefaultCipherSuites = []uint16{
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
		tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,

		// Best disabled, as they don't provide Forward Secrecy,
		// but might be necessary for some clients
		// tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
		// tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
	}

	// DefaultMinVersion defines the recommended minimum version to use for the TLS protocol (1.2)
	DefaultMinVersion uint16 = tls.VersionTLS12

	// DefaultReadTimeout sets the maximum time a client has to fully stream a request (5s)
	DefaultReadTimeout = 5 * time.Second
	// DefaultWriteTimeout sets the maximum amount of time a handler has to fully process a request (10s)
	DefaultWriteTimeout = 10 * time.Second
	// DefaultIdleTimeout sets the maximum amount of time a Keep-Alive connection can remain idle before
	// being recycled (120s)
	DefaultIdleTimeout = 120 * time.Second
	// DefaultReadHeaderTimeout sets the maximum amount of time a client has to fully stream a request header (5s)
	DefaultReadHeaderTimeout = DefaultReadTimeout
)

// WithDefaults patches a http.Server based on a best practice configuration
// from Cloudflare: https://blog.cloudflare.com/exposing-go-on-the-internet/
//
// Timeouts and cipher suites that srv already sets are kept, and so is a minimum
// TLS version above DefaultMinVersion. A lower one is raised to
// DefaultMinVersion. The key exchange mechanisms are left to crypto/tls, which
// prefers hybrid post-quantum key exchanges, unless srv or
// DefaultCurvePreferences sets them.
//
// You can override the defaults by mutating the Default* variables exposed
// by this package
func WithDefaults(srv *http.Server) *http.Server {
	if srv.TLSConfig == nil {
		srv.TLSConfig = &tls.Config{}
	}

	srv.TLSConfig.MinVersion = max(srv.TLSConfig.MinVersion, DefaultMinVersion)

	if len(srv.TLSConfig.CurvePreferences) == 0 {
		srv.TLSConfig.CurvePreferences = DefaultCurvePreferences
	}

	if len(srv.TLSConfig.CipherSuites) == 0 {
		srv.TLSConfig.CipherSuites = DefaultCipherSuites
	}

	if srv.ReadTimeout == 0 {
		srv.ReadTimeout = DefaultReadTimeout
	}

	if srv.ReadHeaderTimeout == 0 {
		srv.ReadHeaderTimeout = DefaultReadHeaderTimeout
	}

	if srv.WriteTimeout == 0 {
		srv.WriteTimeout = DefaultWriteTimeout
	}

	if srv.IdleTimeout == 0 {
		srv.IdleTimeout = DefaultIdleTimeout
	}

	return srv
}
