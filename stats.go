package main

import (
	"errors"
	"math"
)

var errInsufficientData = errors.New("at least two data points are required")
var errZeroVariance = errors.New("Pearson correlation is undefined for data with zero variance")
var errResultOutOfRange = errors.New("statistical result is outside the float64 range")

type calculationStatus uint8

const (
	calculationOK calculationStatus = iota
	calculationZeroVariance
	calculationOverflow
)

// statistics calculates y = slope*x + intercept and Pearson's r. The x value
// of each item is its zero-based position in the input, as required by the
// exercise.
func statistics(values []float64) (slope, intercept, correlation float64, err error) {
	if len(values) < 2 {
		return 0, 0, 0, errInsufficientData
	}

	allEqual := true
	maxAbsY := 0.0
	for i, y := range values {
		if i > 0 && y != values[0] {
			allEqual = false
		}
		maxAbsY = math.Max(maxAbsY, math.Abs(y))
	}
	if allEqual {
		return 0, 0, 0, errZeroVariance
	}

	// Preserve the exact calculation path used for ordinary inputs. If a
	// finite input overflows an intermediate sum (or underflows its variance),
	// retry after scaling every y value into [-1, 1]. Pearson's r is unchanged
	// by positive scaling; the slope and intercept are scaled back afterwards.
	if slope, intercept, correlation, status := calculateStatistics(values, 1); status == calculationOK {
		return slope, intercept, correlation, nil
	}

	slope, intercept, correlation, status := calculateStatistics(values, maxAbsY)
	switch status {
	case calculationOK:
		return slope, intercept, correlation, nil
	case calculationZeroVariance:
		return 0, 0, 0, errZeroVariance
	default:
		return 0, 0, 0, errResultOutOfRange
	}
}

func calculateStatistics(values []float64, yScale float64) (slope, intercept, correlation float64, status calculationStatus) {
	// Accumulating deviations from the means avoids the loss of precision that
	// can occur when subtracting two large squared sums.
	n := float64(len(values))
	meanX := (n - 1) / 2
	meanY := 0.0
	for _, y := range values {
		meanY += y / yScale
	}
	meanY /= n
	if !isFinite(meanY) {
		return 0, 0, 0, calculationOverflow
	}

	var sumXX, sumYY, sumXY float64
	for i, y := range values {
		dx := float64(i) - meanX
		dy := y/yScale - meanY
		sumXX += dx * dx
		sumYY += dy * dy
		sumXY += dx * dy
	}

	if sumXX == 0 || sumYY == 0 {
		return 0, 0, 0, calculationZeroVariance
	}
	if !isFinite(sumXX) || !isFinite(sumYY) || !isFinite(sumXY) {
		return 0, 0, 0, calculationOverflow
	}

	normalizedSlope := sumXY / sumXX
	normalizedIntercept := meanY - normalizedSlope*meanX
	slope = normalizedSlope * yScale
	intercept = normalizedIntercept * yScale
	varianceProduct := sumXX * sumYY
	if !isFinite(varianceProduct) || varianceProduct == 0 {
		return 0, 0, 0, calculationOverflow
	}
	correlation = sumXY / math.Sqrt(varianceProduct)
	if !isFinite(slope) || !isFinite(intercept) || !isFinite(correlation) {
		return 0, 0, 0, calculationOverflow
	}

	// Floating-point round-off can produce a value a few ulps outside the
	// mathematical [-1, 1] range.
	correlation = math.Max(-1, math.Min(1, correlation))
	return slope, intercept, correlation, calculationOK
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
