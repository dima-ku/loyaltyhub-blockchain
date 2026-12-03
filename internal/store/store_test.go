package store

import (
	"errors"
	"testing"
)

func TestCalculateBonus(t *testing.T) {
	tests := []struct {
		name    string
		amount  int64
		percent int
		want    int64
		wantErr error
	}{
		{name: "five percent", amount: 1000, percent: 5, want: 50},
		{name: "rounds down", amount: 999, percent: 5, want: 49},
		{name: "zero result", amount: 1, percent: 5, wantErr: ErrInvalidState},
		{name: "invalid rate", amount: 1000, percent: 101, wantErr: ErrInvalidState},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateBonus(tt.amount, tt.percent)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CalculateBonus() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("CalculateBonus() = %d, want %d", got, tt.want)
			}
		})
	}
}
