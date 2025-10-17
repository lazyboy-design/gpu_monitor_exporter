package gpu

import (
	"testing"
)

func TestNormalizePCIBusID(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Full format with domain",
			input:    "00000000:18:00.0",
			expected: "18:00.0",
		},
		{
			name:     "Short format",
			input:    "18:00.0",
			expected: "18:00.0",
		},
		{
			name:     "Uppercase to lowercase",
			input:    "00000000:AA:00.0",
			expected: "aa:00.0",
		},
		{
			name:     "Mixed case",
			input:    "0000:1B:00.0",
			expected: "1b:00.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizePCIBusID(tt.input)
			if result != tt.expected {
				t.Errorf("NormalizePCIBusID(%s) = %s, want %s", tt.input, result, tt.expected)
			}
		})
	}
}
