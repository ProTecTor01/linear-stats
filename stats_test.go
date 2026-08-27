package main

import (
	"errors"
	"math"
	"testing"
)

func TestStatistics(t *testing.T) {
	tests := []struct {
		name                     string
		values                   []float64
		wantSlope, wantIntercept float64
		wantCorrelation          float64
	}{
		{
			name:            "perfect positive line",
			values:          []float64{1, 3, 5, 7},
			wantSlope:       2,
			wantIntercept:   1,
			wantCorrelation: 1,
		},
		{
			name:            "perfect negative line",
			values:          []float64{7, 5, 3, 1},
			wantSlope:       -2,
			wantIntercept:   7,
			wantCorrelation: -1,
		},
		{
			name:            "exercise sample",
			values:          []float64{189, 113, 121, 114, 145, 110},
			wantSlope:       -8.742857142857142,
			wantIntercept:   153.85714285714286,
			wantCorrelation: -0.5330331011560401,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slope, intercept, correlation, err := statistics(tt.values)
			if err != nil {
				t.Fatalf("statistics() error = %v", err)
			}
			assertClose(t, "slope", slope, tt.wantSlope)
			assertClose(t, "intercept", intercept, tt.wantIntercept)
			assertClose(t, "correlation", correlation, tt.wantCorrelation)
		})
	}
}

func TestStatisticsRejectsInvalidDataSets(t *testing.T) {
	if _, _, _, err := statistics([]float64{42}); !errors.Is(err, errInsufficientData) {
		t.Fatalf("statistics(one value) error = %v, want %v", err, errInsufficientData)
	}
	if _, _, _, err := statistics([]float64{42, 42}); !errors.Is(err, errZeroVariance) {
		t.Fatalf("statistics(constant values) error = %v, want %v", err, errZeroVariance)
	}
	if _, _, _, err := statistics([]float64{math.MaxFloat64, math.MaxFloat64}); !errors.Is(err, errZeroVariance) {
		t.Fatalf("statistics(constant MaxFloat64 values) error = %v, want %v", err, errZeroVariance)
	}
}

func TestStatisticsAvoidsOverflowForFiniteValues(t *testing.T) {
	slope, intercept, correlation, err := statistics([]float64{math.MaxFloat64, math.MaxFloat64 / 2})
	if err != nil {
		t.Fatalf("statistics() error = %v", err)
	}
	if !isFinite(slope) || !isFinite(intercept) || !isFinite(correlation) {
		t.Fatalf("statistics() returned non-finite results: slope=%v intercept=%v correlation=%v", slope, intercept, correlation)
	}
	if slope != -math.MaxFloat64/2 || intercept != math.MaxFloat64 || correlation != -1 {
		t.Errorf("statistics() = (%v, %v, %v), want (%v, %v, -1)", slope, intercept, correlation, -math.MaxFloat64/2, math.MaxFloat64)
	}
}

func TestStatisticsAvoidsOverflowInVarianceProduct(t *testing.T) {
	slope, intercept, correlation, err := statistics([]float64{0, 0, 1.2e154})
	if err != nil {
		t.Fatalf("statistics() error = %v", err)
	}
	assertRelativeClose(t, "slope", slope, 6e153)
	assertRelativeClose(t, "intercept", intercept, -2e153)
	assertClose(t, "correlation", correlation, math.Sqrt(3)/2)
}

func assertClose(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("%s = %.16g, want %.16g", name, got, want)
	}
}

func assertRelativeClose(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs((got-want)/want) > 1e-12 {
		t.Errorf("%s = %.16g, want %.16g", name, got, want)
	}
}
