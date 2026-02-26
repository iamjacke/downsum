package tokencount_test

import (
	"testing"

	"github.com/Jacke/downsum/pkg/tokencount"
)

func TestEstimate(t *testing.T) {
	tests := []struct {
		text string
		want int
	}{
		{"", 0},
		{"a", 1},
		{"abcd", 1},
		{"abcde", 2},
		{"hello world", 3},  // 11 chars → (11+3)/4 = 3
		{"hello world!", 3}, // 12 chars → 3
	}
	for _, tc := range tests {
		got := tokencount.Estimate(tc.text)
		if got != tc.want {
			t.Errorf("Estimate(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
}

func TestEstimateEmpty(t *testing.T) {
	if got := tokencount.Estimate(""); got != 0 {
		t.Errorf("Estimate(\"\") = %d, want 0", got)
	}
}

func TestEstimateMessages(t *testing.T) {
	// No messages → just primer (3)
	got := tokencount.EstimateMessages(nil)
	if got != 3 {
		t.Errorf("EstimateMessages(nil) = %d, want 3", got)
	}

	// One message: primer(3) + overhead(4) + role tokens + content tokens
	pairs := [][2]string{{"user", "hello"}}
	got = tokencount.EstimateMessages(pairs)
	// "user" = 1 token, "hello" = 2 tokens (5 chars → ceil(5/4)=2); total = 3+4+1+2=10
	if got < 8 || got > 15 {
		t.Errorf("EstimateMessages single pair = %d, expected roughly 10", got)
	}
}

func TestEstimateWords(t *testing.T) {
	if got := tokencount.EstimateWords(""); got != 0 {
		t.Errorf("EstimateWords(\"\") = %d, want 0", got)
	}

	// 10 words → (10*13+9)/10 = (130+9)/10 = 13
	text := "one two three four five six seven eight nine ten"

	got := tokencount.EstimateWords(text)
	if got != 13 {
		t.Errorf("EstimateWords(10 words) = %d, want 13", got)
	}
}
