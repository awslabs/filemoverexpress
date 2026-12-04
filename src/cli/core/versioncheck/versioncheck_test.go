package versioncheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/awslabs/filemoverexpress/events"
	"github.com/awslabs/filemoverexpress/types/eventtypes"
)

type fakeFetcher struct {
	tag   string
	notes []string
	err   error
}

func (f fakeFetcher) LatestRelease(context.Context) (string, []string, error) {
	return f.tag, f.notes, f.err
}

// captureVersionEvent registers a bus listener, runs fn, and returns the first
// NewVersionAvailableEvent delivered within the window (nil if none).
func captureVersionEvent(t *testing.T, id string, fn func()) *eventtypes.NewVersionAvailableEvent {
	t.Helper()
	ch := make(chan eventtypes.Event, 8)
	require.NoError(t, events.Events.RegisterListener(id, ch, eventtypes.NewVersionAvailableEventType))

	fn()

	select {
	case evt := <-ch:
		nv, ok := evt.(*eventtypes.NewVersionAvailableEvent)
		require.True(t, ok)
		return nv
	case <-time.After(500 * time.Millisecond):
		return nil
	}
}

func newTestChecker(current string, f ReleaseFetcher) *Checker {
	return &Checker{
		fetcher:        f,
		currentVersion: current,
		interval:       time.Hour,
		initialDelay:   time.Millisecond,
	}
}

func TestCheckOnce_EmitsWhenNewer(t *testing.T) {
	c := newTestChecker("1.2.0", fakeFetcher{tag: "1.3.0", notes: []string{"New stuff"}})

	evt := captureVersionEvent(t, "test-emit-newer", func() {
		c.checkOnce(context.Background())
	})

	require.NotNil(t, evt)
	assert.Equal(t, "1.3.0", evt.NewVersion)
	assert.Equal(t, "1.2.0", evt.CurrentVersion)
	assert.Equal(t, []string{"New stuff"}, evt.ReleaseNotes)
}

func TestCheckOnce_StripsVPrefixFromTag(t *testing.T) {
	c := newTestChecker("1.2.0", fakeFetcher{tag: "v1.3.0"})

	evt := captureVersionEvent(t, "test-emit-vprefix", func() {
		c.checkOnce(context.Background())
	})

	require.NotNil(t, evt)
	assert.Equal(t, "1.3.0", evt.NewVersion)
}

func TestCheckOnce_NoEmitWhenEqualOrOlder(t *testing.T) {
	for _, tag := range []string{"1.2.0", "1.1.0", "1.2.0-rc3"} {
		c := newTestChecker("1.2.0", fakeFetcher{tag: tag})
		evt := captureVersionEvent(t, "test-noemit-"+tag, func() {
			c.checkOnce(context.Background())
		})
		assert.Nil(t, evt, "tag %q should not trigger an update event", tag)
	}
}

func TestCheckOnce_PrereleaseRunnerGetsGARelease(t *testing.T) {
	// A user on 1.2.0-rc2 should be told about the 1.2.0 GA.
	c := newTestChecker("1.2.0-rc2", fakeFetcher{tag: "1.2.0"})

	evt := captureVersionEvent(t, "test-prerelease-runner", func() {
		c.checkOnce(context.Background())
	})

	require.NotNil(t, evt)
	assert.Equal(t, "1.2.0", evt.NewVersion)
}

func TestCheckOnce_NoEmitOnFetchError(t *testing.T) {
	c := newTestChecker("1.2.0", fakeFetcher{err: assert.AnError})
	evt := captureVersionEvent(t, "test-fetch-error", func() {
		c.checkOnce(context.Background())
	})
	assert.Nil(t, evt)
}

func TestCheckOnce_NoEmitOnUnparseableTag(t *testing.T) {
	c := newTestChecker("1.2.0", fakeFetcher{tag: "not-a-version"})
	evt := captureVersionEvent(t, "test-bad-tag", func() {
		c.checkOnce(context.Background())
	})
	assert.Nil(t, evt)
}

func TestCheckOnce_NoEmitOnUnparseableCurrent(t *testing.T) {
	c := newTestChecker("garbage", fakeFetcher{tag: "1.3.0"})
	evt := captureVersionEvent(t, "test-bad-current", func() {
		c.checkOnce(context.Background())
	})
	assert.Nil(t, evt)
}

func TestStart_SkipsDevBuild(t *testing.T) {
	c := newTestChecker("0.0.0-local-dev", fakeFetcher{tag: "9.9.9"})
	assert.False(t, c.Start(context.Background()))
}

func TestStart_SkipsEmptyVersion(t *testing.T) {
	c := newTestChecker("", fakeFetcher{tag: "9.9.9"})
	assert.False(t, c.Start(context.Background()))
}

func TestStart_SkipsWhenDisabled(t *testing.T) {
	t.Setenv(disableEnvVar, "1")
	c := newTestChecker("1.2.0", fakeFetcher{tag: "9.9.9"})
	assert.False(t, c.Start(context.Background()))
}

func TestStart_RunsAndEmits(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := newTestChecker("1.2.0", fakeFetcher{tag: "2.0.0", notes: []string{"Big release"}})

	evt := captureVersionEvent(t, "test-start-runs", func() {
		assert.True(t, c.Start(ctx))
	})

	require.NotNil(t, evt)
	assert.Equal(t, "2.0.0", evt.NewVersion)
}

func TestRun_StopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	c := newTestChecker("1.2.0", fakeFetcher{tag: "1.2.0"})
	c.initialDelay = time.Hour // ensure the loop is parked on the timer

	done := make(chan struct{})
	go func() {
		c.run(ctx)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("run did not return after context cancel")
	}
}

func TestPackageStart_NoopWithoutVersion(t *testing.T) {
	// globals version is unset in tests, so the package entry point is a no-op
	// and makes no network call.
	evt := captureVersionEvent(t, "test-package-start", func() {
		Start(context.Background())
	})
	assert.Nil(t, evt)
}

func TestGitHubFetcher_LatestRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, userAgent, r.Header.Get("User-Agent"))
		_, _ = w.Write([]byte(`{"tag_name":"1.4.0","body":"Line one\n\nLine two"}`))
	}))
	defer srv.Close()

	g := &gitHubFetcher{client: srv.Client(), url: srv.URL}
	tag, notes, err := g.LatestRelease(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "1.4.0", tag)
	assert.Equal(t, []string{"Line one", "Line two"}, notes)
}

func TestGitHubFetcher_Non200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	g := &gitHubFetcher{client: srv.Client(), url: srv.URL}
	_, _, err := g.LatestRelease(context.Background())
	assert.Error(t, err)
}

func TestGitHubFetcher_EmptyTag(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"  ","body":"x"}`))
	}))
	defer srv.Close()

	g := &gitHubFetcher{client: srv.Client(), url: srv.URL}
	_, _, err := g.LatestRelease(context.Background())
	assert.Error(t, err)
}

func TestGitHubFetcher_BodyReadError(t *testing.T) {
	// Declaring more bytes than are written makes the client's read fail with an
	// unexpected EOF, exercising the io.ReadAll error path.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("short"))
	}))
	defer srv.Close()

	g := &gitHubFetcher{client: srv.Client(), url: srv.URL}
	_, _, err := g.LatestRelease(context.Background())
	assert.Error(t, err)
}

func TestGitHubFetcher_BadJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	g := &gitHubFetcher{client: srv.Client(), url: srv.URL}
	_, _, err := g.LatestRelease(context.Background())
	assert.Error(t, err)
}

func TestGitHubFetcher_RequestError(t *testing.T) {
	g := &gitHubFetcher{client: &http.Client{}, url: "http://127.0.0.1:0"}
	_, _, err := g.LatestRelease(context.Background())
	assert.Error(t, err)
}

func TestGitHubFetcher_BadURL(t *testing.T) {
	// A control character makes http.NewRequestWithContext fail before any I/O.
	g := &gitHubFetcher{client: &http.Client{}, url: "http://\x7f.example"}
	_, _, err := g.LatestRelease(context.Background())
	assert.Error(t, err)
}

func TestReleaseNotesFromBody(t *testing.T) {
	assert.Empty(t, releaseNotesFromBody(""))
	assert.Equal(t, []string{"a", "b"}, releaseNotesFromBody("a\n\n  b  \n"))

	var sb string
	for i := 0; i < maxReleaseNotes+10; i++ {
		sb += "line\n"
	}
	assert.Len(t, releaseNotesFromBody(sb), maxReleaseNotes)
}

func TestNewChecker_Defaults(t *testing.T) {
	c := NewChecker("1.2.0")
	assert.Equal(t, "1.2.0", c.currentVersion)
	assert.Equal(t, defaultInterval, c.interval)
	assert.Equal(t, initialDelay, c.initialDelay)
	assert.NotNil(t, c.fetcher)
}
