package cache

import (
	"testing"
	"time"
)

// TestNode_IsExpired tests the TTL expiration logic
func TestNode_IsExpired(t *testing.T) {
	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{
			name:      "no expiration (zero value)",
			expiresAt: time.Time{},
			want:      false,
		},
		{
			name:      "expires in future",
			expiresAt: time.Now().Add(1 * time.Hour),
			want:      false,
		},
		{
			name:      "expired in past",
			expiresAt: time.Now().Add(-1 * time.Hour),
			want:      true,
		},
		{
			name:      "expires now (edge case)",
			expiresAt: time.Now().Add(-1 * time.Millisecond),
			want:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &Node{
				Key:       "test-key",
				Value:     "test-value",
				ExpiresAt: tt.expiresAt,
			}

			got := node.IsExpired()
			if got != tt.want {
				t.Errorf("IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}
