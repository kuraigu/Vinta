package backend

import "testing"

func TestComputeFramePacingMetrics(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		low, stutters, avg, p99 := computeFramePacingMetrics(nil)
		if low != 0 || stutters != 0 || avg != 0 || p99 != 0 {
			t.Fatalf("got (%d, %d, %.1f, %.1f), want all zeros", low, stutters, avg, p99)
		}
	})

	t.Run("few samples returns frametimes without low or stutters", func(t *testing.T) {
		samples := []float64{16.66, 16.67, 20.04}
		low, stutters, avg, p99 := computeFramePacingMetrics(samples)
		if low != 0 || stutters != 0 {
			t.Fatalf("got low=%d stutters=%d, want 0, 0", low, stutters)
		}
		if avg != 17.8 {
			t.Fatalf("avgFrameMs = %.1f, want 17.8", avg)
		}
		if p99 != 16.7 {
			t.Fatalf("p99FrameMs = %.1f, want 16.7", p99)
		}
	})

	t.Run("steady 60fps", func(t *testing.T) {
		samples := make([]float64, 60)
		for i := range samples {
			samples[i] = 16.6667
		}
		low, stutters, avg, p99 := computeFramePacingMetrics(samples)
		if low != 59 && low != 60 {
			t.Fatalf("onePercentLow = %d, want 59 or 60", low)
		}
		if stutters != 0 {
			t.Fatalf("stutters = %d, want 0", stutters)
		}
		if avg != 16.7 || p99 != 16.7 {
			t.Fatalf("got avg=%.1f p99=%.1f, want 16.7, 16.7", avg, p99)
		}
	})

	t.Run("hitch detection and immutability", func(t *testing.T) {
		samples := make([]float64, 100)
		samples[0] = 40.0
		for i := 1; i < len(samples); i++ {
			samples[i] = 8.33
		}
		low, stutters, avg, p99 := computeFramePacingMetrics(samples)
		if samples[0] != 40.0 {
			t.Fatalf("input slice was mutated: samples[0] = %.2f", samples[0])
		}
		if stutters != 1 {
			t.Fatalf("stutters = %d, want 1", stutters)
		}
		if avg != 8.6 {
			t.Fatalf("avgFrameMs = %.1f, want 8.6", avg)
		}
		if p99 != 8.3 {
			t.Fatalf("p99FrameMs = %.1f, want 8.3", p99)
		}
		if low != 120 {
			t.Fatalf("onePercentLow = %d, want 120", low)
		}
	})
}
