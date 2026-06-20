package mlx

import (
	"testing"
)

func TestParseSize(t *testing.T) {
	tests := []struct {
		input    string
		expected uint64
		ok       bool
	}{
		{"12G", 12 * 1024 * 1024 * 1024, true},
		{"8g", 8 * 1024 * 1024 * 1024, true},
		{"512M", 512 * 1024 * 1024, true},
		{"256m", 256 * 1024 * 1024, true},
		{"1024K", 1024 * 1024, true},
		{"2048k", 2048 * 1024, true},
		{"8589934592", 8589934592, true},
		{"  4G  ", 4 * 1024 * 1024 * 1024, true},
		{"", 0, false},
		{"abc", 0, false},
		{"12.5G", 0, false},
	}

	for _, tc := range tests {
		got, ok := parseSize(tc.input)
		if ok != tc.ok {
			t.Errorf("parseSize(%q) ok = %v, want %v", tc.input, ok, tc.ok)
		}
		if ok && got != tc.expected {
			t.Errorf("parseSize(%q) = %d, want %d", tc.input, got, tc.expected)
		}
	}
}

func TestMemoryLimits(t *testing.T) {
	skipIfNoMLX(t)

	// Since MLX calls need to be run on an MLX-initialized thread,
	// wrap this in withMLXThread.
	withMLXThread(t, func() {
		// Test GetMemoryLimit
		initialLimit := GetMemoryLimit()

		// Test SetMemoryLimit
		testLimit := uint64(4 * 1024 * 1024 * 1024) // 4 GB
		prevLimit := SetMemoryLimit(testLimit)
		if prevLimit != initialLimit {
			t.Logf("SetMemoryLimit returned %d, expected initial limit %d", prevLimit, initialLimit)
		}

		newLimit := GetMemoryLimit()
		if newLimit != testLimit {
			t.Errorf("GetMemoryLimit() = %d, want %d", newLimit, testLimit)
		}

		// Restore original limit
		SetMemoryLimit(initialLimit)
		restoredLimit := GetMemoryLimit()
		if restoredLimit != initialLimit {
			t.Errorf("failed to restore memory limit: restored = %d, want %d", restoredLimit, initialLimit)
		}

		// Test SetCacheLimit
		// Cache limits can be set; returns previous cache limit
		cacheLimit := uint64(1 * 1024 * 1024 * 1024) // 1 GB
		prevCacheLimit := SetCacheLimit(cacheLimit)
		t.Logf("SetCacheLimit set successfully. Previous: %d", prevCacheLimit)

		// Test SetWiredLimit
		wiredLimit := uint64(2 * 1024 * 1024 * 1024) // 2 GB
		prevWiredLimit := SetWiredLimit(wiredLimit)
		t.Logf("SetWiredLimit set successfully. Previous: %d", prevWiredLimit)
	})
}
