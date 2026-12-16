// Copyright © 2022 Ory Corp
// SPDX-License-Identifier: Apache-2.0

package graceful

import (
	"context"
	"errors"
	"io/ioutil"
	"net"
	"net/http"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testServer struct {
	delay time.Duration
}

func (s *testServer) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	time.Sleep(s.delay)
	rw.Write([]byte("hi"))
}

// listen opens the listener before the server starts, so that requests sent in
// the meantime wait in the accept queue instead of being refused.
func listen(t *testing.T, addr string) net.Listener {
	listener, err := net.Listen("tcp", addr)
	require.NoError(t, err)
	return listener
}

func serve(server *http.Server, listener net.Listener) StartFunc {
	return func() error { return server.Serve(listener) }
}

func TestGraceful(t *testing.T) {
	t.Run("case=in-time", func(t *testing.T) {
		listener := listen(t, "localhost:54931")
		server := WithDefaults(&http.Server{
			Handler: &testServer{delay: time.Second * 3},
		})

		go func() {
			require.NoError(t, Graceful(serve(server, listener), server.Shutdown))
		}()

		res, err := http.Get("http://localhost:54931/")

		syscall.Kill(syscall.Getpid(), syscall.SIGINT)

		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, res.StatusCode)

		all, err := ioutil.ReadAll(res.Body)
		require.NoError(t, err)
		assert.Equal(t, []byte("hi"), all)
	})

	t.Run("case=timeout during shutdown", func(t *testing.T) {
		listener := listen(t, "localhost:54932")
		server := WithDefaults(&http.Server{
			Handler: &testServer{delay: time.Second * 10},
		})

		done := make(chan error)
		go func() {
			done <- Graceful(serve(server, listener), server.Shutdown)
		}()

		// Kill the server after 1s
		go func() {
			time.Sleep(1 * time.Second)
			syscall.Kill(syscall.Getpid(), syscall.SIGINT)
		}()

		_, err := http.Get("http://localhost:54932/")
		require.Error(t, err)

		require.ErrorIs(t, <-done, context.DeadlineExceeded)
	})

	t.Run("case=canceled", func(t *testing.T) {
		listener := listen(t, "localhost:54933")
		server := WithDefaults(&http.Server{
			Handler: &testServer{delay: 0},
		})

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error)
		go func() {
			done <- GracefulContext(ctx, serve(server, listener), server.Shutdown)
		}()

		_, err := http.Get("http://localhost:54933/")
		require.NoError(t, err)
		cancel()
		require.NoError(t, <-done)
	})

	t.Run("case=canceled (timeout during shutdown)", func(t *testing.T) {
		listener := listen(t, "localhost:54934")
		server := WithDefaults(&http.Server{
			Handler: &testServer{delay: time.Second * 10},
		})

		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error)
		go func() {
			done <- GracefulContext(ctx, serve(server, listener), server.Shutdown)
		}()

		// Kill the server after 1s
		go func() {
			time.Sleep(1 * time.Second)
			cancel()
		}()

		_, err := http.Get("http://localhost:54934/")
		require.Error(t, err)

		require.ErrorIs(t, <-done, context.DeadlineExceeded)
	})

	t.Run("case=start-error", func(t *testing.T) {
		startErr := errors.New("Test error")

		start := func() error { return startErr }
		shutdown := func(c context.Context) error {
			return nil
		}

		err := Graceful(start, shutdown)
		require.Equal(t, startErr, err)
	})

	t.Run("case=manual-shutdown", func(t *testing.T) {
		server := WithDefaults(&http.Server{
			Addr:    "localhost:54935",
			Handler: &testServer{delay: 0},
		})

		done := make(chan error)
		go func() {
			done <- Graceful(server.ListenAndServe, server.Shutdown)
		}()

		require.Eventually(t, func() bool {
			res, err := http.Get("http://localhost:54935/")
			if err != nil {
				return false
			}
			_ = res.Body.Close()
			return res.StatusCode == http.StatusOK
		}, 2*time.Second, 10*time.Millisecond)

		require.NoError(t, server.Shutdown(context.Background()))

		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(2 * time.Second):
			t.Fatal("Graceful did not return after http.Server.Shutdown")
		}
	})

	time.Sleep(time.Second) // clean up
}
