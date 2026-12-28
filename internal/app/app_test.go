package app

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// startSlowServer runs serve with one request in flight. The handler blocks
// until release is closed or the request is dropped.
func startSlowServer(t *testing.T, timeout time.Duration) (addr string, cancel context.CancelFunc, release chan struct{}, serveDone, reqDone chan error) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	release = make(chan struct{})
	started := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-release:
			io.WriteString(w, "done")
		case <-r.Context().Done():
		}
	})}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	serveDone = make(chan error, 1)
	go func() { serveDone <- serve(ctx, srv, ln, timeout) }()

	reqDone = make(chan error, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			reqDone <- err
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err == nil && string(body) != "done" {
			err = errors.New("unexpected body: " + string(body))
		}
		reqDone <- err
	}()

	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("request never reached the handler")
	}
	return ln.Addr().String(), cancel, release, serveDone, reqDone
}

func wait(t *testing.T, what string, ch <-chan error) error {
	t.Helper()
	select {
	case err := <-ch:
		return err
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		return nil
	}
}

func TestServe_FinishesInFlightRequests(t *testing.T) {
	addr, cancel, release, serveDone, reqDone := startSlowServer(t, 5*time.Second)
	cancel()

	// New connections must be refused while the old request is still running.
	deadline := time.Now().Add(2 * time.Second)
	for {
		conn, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			break
		}
		conn.Close()
		if time.Now().After(deadline) {
			t.Fatal("still accepting connections after shutdown began")
		}
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case err := <-serveDone:
		t.Fatalf("serve returned before the request finished: %v", err)
	default:
	}

	close(release)
	if err := wait(t, "request", reqDone); err != nil {
		t.Errorf("in-flight request failed: %v", err)
	}
	if err := wait(t, "serve", serveDone); err != nil {
		t.Errorf("serve() = %v, want nil", err)
	}
}

func TestServe_GivesUpAfterTimeout(t *testing.T) {
	_, cancel, _, serveDone, reqDone := startSlowServer(t, 50*time.Millisecond)
	cancel()

	if err := wait(t, "serve", serveDone); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("serve() = %v, want deadline exceeded", err)
	}
	if err := wait(t, "request", reqDone); err == nil {
		t.Error("request should have been dropped")
	}
}
