package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestAddCache(t *testing.T) {
	// run every 5 seconds
	const interval = 5 * time.Second

	cases := []struct {
		name  string
		key   string
		value []byte
	}{
		{name: "simple value", key: "https://example.com", value: []byte("testdata")},
		{name: "url with query", key: "https://example.com/path?offset=20", value: []byte("moretestdata")},
		{name: "empty value", key: "https://example.com/empty", value: []byte{}},
	}

	for _, c := range cases {
		cache := NewCache(interval)
		cache.Add(c.key, c.value)

		got, ok := cache.Get(c.key)
		if !ok {
			t.Fatalf("expected to find key %q", c.key)
		}
		if !bytes.Equal(got.val, c.value) {
			t.Errorf("got %q, want %q", got.val, c.value)
		}
	}
}

func TestMissingKey(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	if _, ok := cache.Get("does-not-exist"); ok {
		t.Error("expected ok to be false for a missing key")
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + (5 * time.Millisecond)

	cache := NewCache(baseTime)
	cache.Add("https://test.com", []byte("testdata"))

	// confirm doesn't delete before
	if _, ok := cache.Get("https://test.com"); !ok {
		t.Errorf("expected to find key before reaping")
		return
	}

	// wait
	time.Sleep(waitTime)

	// confirm removed after deadline
	if _, ok := cache.Get("https://test.com"); ok {
		t.Errorf("expected key to be reaped after %v", waitTime)
		return
	}
}
