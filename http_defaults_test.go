// Copyright © 2022 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package graceful

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithDefaults(t *testing.T) {
	for _, tc := range []struct {
		name         string
		server       *http.Server
		curves       []tls.CurveID
		cipherSuites []uint16
		minVersion   uint16
	}{
		{
			name:         "empty server",
			server:       &http.Server{},
			cipherSuites: DefaultCipherSuites,
			minVersion:   DefaultMinVersion,
		},
		{
			name: "empty lists and a lower minimum version",
			server: &http.Server{
				TLSConfig: &tls.Config{
					CurvePreferences: []tls.CurveID{},
					MinVersion:       tls.VersionTLS10,
					CipherSuites:     []uint16{},
				},
			},
			cipherSuites: DefaultCipherSuites,
			minVersion:   DefaultMinVersion,
		},
		{
			name: "caller settings",
			server: &http.Server{
				TLSConfig: &tls.Config{
					CurvePreferences: []tls.CurveID{tls.SecP384r1MLKEM1024},
					MinVersion:       tls.VersionTLS13,
					CipherSuites:     []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256},
				},
			},
			curves:       []tls.CurveID{tls.SecP384r1MLKEM1024},
			cipherSuites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256},
			minVersion:   tls.VersionTLS13,
		},
	} {
		t.Run("case="+tc.name, func(t *testing.T) {
			server := WithDefaults(tc.server)
			if len(tc.curves) == 0 {
				assert.Empty(t, server.TLSConfig.CurvePreferences)
			} else {
				assert.Equal(t, tc.curves, server.TLSConfig.CurvePreferences)
			}
			assert.Equal(t, tc.cipherSuites, server.TLSConfig.CipherSuites)
			assert.Equal(t, tc.minVersion, server.TLSConfig.MinVersion)
			assert.Equal(t, DefaultIdleTimeout, server.IdleTimeout)
			assert.Equal(t, DefaultReadTimeout, server.ReadTimeout)
			assert.Equal(t, DefaultReadHeaderTimeout, server.ReadHeaderTimeout)
			assert.Equal(t, DefaultWriteTimeout, server.WriteTimeout)
		})
	}

	t.Run("case=assigned DefaultCurvePreferences", func(t *testing.T) {
		original := DefaultCurvePreferences
		t.Cleanup(func() { DefaultCurvePreferences = original })
		DefaultCurvePreferences = []tls.CurveID{tls.CurveP384}

		server := WithDefaults(&http.Server{})
		assert.Equal(t, []tls.CurveID{tls.CurveP384}, server.TLSConfig.CurvePreferences)

		server = WithDefaults(&http.Server{TLSConfig: &tls.Config{CurvePreferences: []tls.CurveID{tls.X25519}}})
		assert.Equal(t, []tls.CurveID{tls.X25519}, server.TLSConfig.CurvePreferences)
	})

	t.Run("case=handshake", func(t *testing.T) {
		ts := httptest.NewUnstartedServer(nil)
		ts.Config = WithDefaults(ts.Config)
		ts.TLS = ts.Config.TLSConfig
		ts.StartTLS()
		t.Cleanup(ts.Close)

		dial := func(t *testing.T, configure func(*tls.Config)) (tls.ConnectionState, error) {
			client := ts.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
			configure(client)
			conn, err := tls.Dial("tcp", ts.Listener.Addr().String(), client)
			if err != nil {
				return tls.ConnectionState{}, err
			}
			t.Cleanup(func() { _ = conn.Close() })
			return conn.ConnectionState(), nil
		}

		t.Run("default client negotiates a hybrid post-quantum group", func(t *testing.T) {
			state, err := dial(t, func(*tls.Config) {})
			require.NoError(t, err)
			assert.Contains(t, []tls.CurveID{tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024}, state.CurveID)
		})

		t.Run("client with only a stronger hybrid group connects", func(t *testing.T) {
			state, err := dial(t, func(c *tls.Config) { c.CurvePreferences = []tls.CurveID{tls.SecP384r1MLKEM1024} })
			require.NoError(t, err)
			assert.Equal(t, tls.SecP384r1MLKEM1024, state.CurveID)
		})

		t.Run("classical client connects", func(t *testing.T) {
			state, err := dial(t, func(c *tls.Config) { c.CurvePreferences = []tls.CurveID{tls.CurveP256} })
			require.NoError(t, err)
			assert.Equal(t, tls.CurveP256, state.CurveID)
		})

		// Go enables this suite by default, so the handshake fails only while
		// DefaultCipherSuites applies.
		t.Run("CBC cipher suite is refused", func(t *testing.T) {
			_, err := dial(t, func(c *tls.Config) {
				c.MaxVersion = tls.VersionTLS12
				c.CipherSuites = []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA}
			})
			require.ErrorContains(t, err, "handshake failure")
		})
	})
}
