package share

import (
	"sync"
	"time"

	"golang.org/x/net/webdav"
)

// The library keeps every lock (with the owner text its LOCK body named) in
// memory until it is released or expires, and the guest picks the lifetime.
// Real clients hold a few small ones, so both are capped.
const (
	maxLocks    = 1024
	maxLockBody = 64 << 10
)

// limitedLocks is the library's in-memory lock system with at most maxLocks
// live locks.
type limitedLocks struct {
	webdav.LockSystem
	mu   sync.Mutex
	live map[string]time.Time // token to expiry; zero never expires
}

func newLimitedLocks() *limitedLocks {
	return &limitedLocks{LockSystem: webdav.NewMemLS(), live: map[string]time.Time{}}
}

func expiry(now time.Time, d time.Duration) time.Time {
	if d < 0 {
		return time.Time{}
	}
	return now.Add(d)
}

func (l *limitedLocks) prune(now time.Time) {
	for token, at := range l.live {
		if !at.IsZero() && !now.Before(at) {
			delete(l.live, token)
		}
	}
}

func (l *limitedLocks) Create(now time.Time, details webdav.LockDetails) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.live) >= maxLocks {
		l.prune(now)
	}
	if len(l.live) >= maxLocks {
		return "", webdav.ErrLocked
	}
	token, err := l.LockSystem.Create(now, details)
	if err == nil {
		l.live[token] = expiry(now, details.Duration)
	}
	return token, err
}

func (l *limitedLocks) Refresh(now time.Time, token string, d time.Duration) (webdav.LockDetails, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	details, err := l.LockSystem.Refresh(now, token, d)
	if err == nil {
		l.live[token] = expiry(now, d)
	}
	return details, err
}

func (l *limitedLocks) Unlock(now time.Time, token string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	err := l.LockSystem.Unlock(now, token)
	if err == nil {
		delete(l.live, token)
	}
	return err
}
