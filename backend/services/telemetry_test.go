package services

import (
	"math"
	"testing"
)

func TestParseGPUEngineType(t *testing.T) {
	tests := []struct {
		name     string
		instance string
		want     string
	}{
		{
			name:     "standard 3D instance",
			instance: "pid_1234_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D",
			want:     "3D",
		},
		{
			name:     "video decode instance",
			instance: "pid_5678_luid_0x00000000_0x000102A3_phys_0_eng_2_engtype_VideoDecode",
			want:     "VideoDecode",
		},
		{
			name:     "fallback when marker absent",
			instance: "custom_counter_instance",
			want:     "custom_counter_instance",
		},
		{
			name:     "fallback when engine type empty",
			instance: "pid_1234_engtype_",
			want:     "pid_1234_engtype_",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseGPUEngineType(tc.instance); got != tc.want {
				t.Fatalf("parseGPUEngineType(%q) = %q, want %q", tc.instance, got, tc.want)
			}
		})
	}
}

func TestAggregateGPUEngineUsage(t *testing.T) {
	tests := []struct {
		name    string
		samples []gpuEngineSample
		want    float64
	}{
		{
			name:    "empty samples",
			samples: nil,
			want:    0,
		},
		{
			name: "single engine",
			samples: []gpuEngineSample{
				{name: "pid_100_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: 42.5},
			},
			want: 42.5,
		},
		{
			name: "multi-process same engine summed",
			samples: []gpuEngineSample{
				{name: "pid_100_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: 25.0},
				{name: "pid_200_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: 35.5},
			},
			want: 60.5,
		},
		{
			name: "multiple engine types take max not sum",
			samples: []gpuEngineSample{
				{name: "pid_100_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: 30.0},
				{name: "pid_200_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: 15.0},
				{name: "pid_300_luid_0x00000000_0x000102A3_phys_0_eng_2_engtype_VideoDecode", value: 62.0},
				{name: "pid_400_luid_0x00000000_0x000102A3_phys_0_eng_1_engtype_Copy", value: 18.0},
			},
			want: 62.0,
		},
		{
			name: "clamps summed engine above 100",
			samples: []gpuEngineSample{
				{name: "pid_100_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: 70.0},
				{name: "pid_200_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: 55.0},
			},
			want: 100.0,
		},
		{
			name: "ignores non-positive and non-finite values",
			samples: []gpuEngineSample{
				{name: "pid_100_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: -10.0},
				{name: "pid_101_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: math.NaN()},
				{name: "pid_102_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: math.Inf(1)},
				{name: "pid_200_luid_0x00000000_0x000102A3_phys_0_eng_0_engtype_3D", value: 22.0},
			},
			want: 22.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := aggregateGPUEngineUsage(tc.samples)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("aggregateGPUEngineUsage() = %v, want %v", got, tc.want)
			}
		})
	}
}
