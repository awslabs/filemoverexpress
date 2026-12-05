// Package versioncheck lets the daemon notice when a newer File Mover Express
// release is published and tell connected clients via a NewVersionAvailableEvent
// on the event bus. The GUI already renders that event (toolbar update icon,
// log line, and a notification); this package is the missing producer.
//
// The check is a single outbound GET to the public GitHub releases API. It
// sends no credentials and no identifying data beyond a static User-Agent, and
// every failure is swallowed (logged at debug) so a network problem never
// disrupts transfers. Set FME_DISABLE_UPDATE_CHECK to any non-empty value to
// turn it off entirely.
package versioncheck

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/awslabs/filemoverexpress/events"
	"github.com/awslabs/filemoverexpress/globals"
	"github.com/awslabs/filemoverexpress/logger"
	"github.com/awslabs/filemoverexpress/types/eventtypes"
)

const (
	latestReleaseURL = "https://api.github.com/repos/awslabs/filemoverexpress/releases/latest"
	httpTimeout      = 10 * time.Second
	defaultInterval  = 24 * time.Hour
	initialDelay     = 10 * time.Second
	userAgent        = "filemoverexpress-update-check"
	devVersionMarker = "-local-dev"
	disableEnvVar    = "FME_DISABLE_UPDATE_CHECK"
	maxReleaseNotes  = 25
	maxResponseBytes = 1 << 20 // 1 MiB cap on the GitHub response body.
)

type (
	// ReleaseFetcher returns the latest published release's tag and its notes
	// (one entry per non-empty line). Implementations must not block longer than
	// their own timeout.
	ReleaseFetcher interface {
		LatestRelease(ctx context.Context) (tag string, notes []string, err error)
	}

	// Checker periodically asks a ReleaseFetcher for the latest release and emits a
	// NewVersionAvailableEvent when it is newer than the running version.
	Checker struct {
		fetcher        ReleaseFetcher
		currentVersion string
		interval       time.Duration
		initialDelay   time.Duration
	}

	// gitHubFetcher reads the latest non-draft, non-prerelease release from the
	// public GitHub releases API.
	gitHubFetcher struct {
		client *http.Client
		url    string
	}

	// githubRelease is the subset of the GitHub release JSON this package reads.
	githubRelease struct {
		TagName string `json:"tag_name"`
		Body    string `json:"body"`
	}
)

// NewChecker builds a Checker for the given running version using the default
// GitHub-backed fetcher and the default poll interval.
func NewChecker(currentVersion string) *Checker {
	return &Checker{
		fetcher:        newGitHubFetcher(),
		currentVersion: currentVersion,
		interval:       defaultInterval,
		initialDelay:   initialDelay,
	}
}

// Start launches the periodic check on its own goroutine and returns
// immediately. It is a no-op (returning false) for a development build or when
// FME_DISABLE_UPDATE_CHECK is set, so callers can log whichever happened. The
// loop runs until ctx is cancelled.
func (c *Checker) Start(ctx context.Context) bool {
	if os.Getenv(disableEnvVar) != "" {
		logger.Debug("Update check disabled via %s", disableEnvVar)
		return false
	}
	if strings.Contains(c.currentVersion, devVersionMarker) || c.currentVersion == "" {
		logger.Debug("Update check skipped for development build %q", c.currentVersion)
		return false
	}

	go c.run(ctx)
	return true
}

func (c *Checker) run(ctx context.Context) {
	timer := time.NewTimer(c.initialDelay)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			c.checkOnce(ctx)
			timer.Reset(c.interval)
		}
	}
}

// checkOnce performs a single fetch-and-compare. Errors are logged at debug and
// otherwise ignored; a failed check must never surface to the user or stop the
// loop.
func (c *Checker) checkOnce(ctx context.Context) {
	tag, notes, err := c.fetcher.LatestRelease(ctx)
	if err != nil {
		logger.Debug("Update check failed: %s", err)
		return
	}

	latest, ok := parseSemver(tag)
	if !ok {
		logger.Debug("Update check: unparseable latest tag %q", tag)
		return
	}
	current, ok := parseSemver(c.currentVersion)
	if !ok {
		logger.Debug("Update check: unparseable current version %q", c.currentVersion)
		return
	}

	if latest.compare(current) <= 0 {
		logger.Debug("Update check: running %q is current (latest %q)", c.currentVersion, tag)
		return
	}

	logger.Info("A newer version is available: %s (running %s)", tag, c.currentVersion)
	events.Events.Send(&eventtypes.NewVersionAvailableEvent{
		NewVersion:     strings.TrimPrefix(tag, "v"),
		CurrentVersion: c.currentVersion,
		ReleaseNotes:   notes,
	})
}

// Start builds a Checker for the running daemon version and starts it. It is
// the one-line entry point the daemon calls.
func Start(ctx context.Context) {
	NewChecker(globals.GetInstance().GetVersion()).Start(ctx)
}

func newGitHubFetcher() *gitHubFetcher {
	return &gitHubFetcher{
		client: &http.Client{Timeout: httpTimeout},
		url:    latestReleaseURL,
	}
}

func (g *gitHubFetcher) LatestRelease(ctx context.Context) (string, []string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.url, nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := g.client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("github releases API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return "", nil, err
	}

	var rel githubRelease
	if err = json.Unmarshal(body, &rel); err != nil {
		return "", nil, err
	}
	if strings.TrimSpace(rel.TagName) == "" {
		return "", nil, fmt.Errorf("github releases API returned an empty tag")
	}

	return rel.TagName, releaseNotesFromBody(rel.Body), nil
}

// releaseNotesFromBody turns a release body into a capped list of non-empty,
// trimmed lines for the NewVersionAvailableEvent.
func releaseNotesFromBody(body string) []string {
	notes := make([]string, 0, maxReleaseNotes)
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		notes = append(notes, trimmed)
		if len(notes) == maxReleaseNotes {
			break
		}
	}
	return notes
}
