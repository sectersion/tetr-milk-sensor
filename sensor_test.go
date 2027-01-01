package main

import (
	"math"
	"testing"
)

func TestSensorPromoterAndTranslation(t *testing.T) {
	p := defaultSensorParams()
	if got := p.promoterActivity(0); math.Abs(got-p.Leak) > 1e-9 {
		t.Fatalf("promoter at 0 = %v, want leak %v", got, p.Leak)
	}
	if got := p.promoterActivity(10000); got < 0.99 {
		t.Fatalf("promoter at high drug = %v, want near 1", got)
	}
	if !(p.promoterActivity(10) < p.promoterActivity(100) && p.promoterActivity(100) < p.promoterActivity(1000)) {
		t.Fatalf("promoter should increase with drug")
	}
	if got := p.translationActivity(0); got != 1 {
		t.Fatalf("translation at 0 = %v, want 1", got)
	}
	if !(p.translationActivity(1000) < p.translationActivity(100) && p.translationActivity(5000) < p.translationActivity(1000)) {
		t.Fatalf("translation should decrease at high drug")
	}
}

func TestSensorBellShapedDoseResponse(t *testing.T) {
	p := defaultSensorParams()
	blank := p.phoneSignalNoiseless(0, 0, 4)
	mid := p.phoneSignalNoiseless(100, 0, 4)
	high := p.phoneSignalNoiseless(5000, 0, 4)
	if mid <= blank*2 {
		t.Fatalf("mid drug signal %v should be clearly above blank %v", mid, blank)
	}
	if high >= mid {
		t.Fatalf("high drug signal %v should fall below mid signal %v (ribosome inhibition)", high, mid)
	}
	peak := findSensorPeak(p, 0, 4, 5000)
	if peak.Drug <= 1 || peak.Drug >= 5000 {
		t.Fatalf("peak drug = %v, want intermediate concentration", peak.Drug)
	}
	if peak.Signal < mid {
		t.Fatalf("peak signal %v < mid signal %v", peak.Signal, mid)
	}
}

func TestSensorMilkMatrixEffects(t *testing.T) {
	p := defaultSensorParams()
	bufferBlank := p.phoneSignalNoiseless(0, 0, 4)
	wholeBlank := p.phoneSignalNoiseless(0, 1, 4)
	if wholeBlank <= bufferBlank {
		t.Fatalf("whole milk blank %v should be higher than buffer blank %v", wholeBlank, bufferBlank)
	}
	bufferMax := p.phoneSignalNoiseless(100, 0, 4)
	wholeMax := p.phoneSignalNoiseless(100, 1, 4)
	if wholeMax >= bufferMax {
		t.Fatalf("whole milk signal %v should be attenuated vs buffer %v", wholeMax, bufferMax)
	}
	bufLOD := estimateSensorLOD(p, 0, 4, 20, 1)
	wholeLOD := estimateSensorLOD(p, 1, 4, 20, 1)
	if !bufLOD.OK || !wholeLOD.OK {
		t.Fatalf("LOD not found: buffer=%+v whole=%+v", bufLOD, wholeLOD)
	}
	if bufLOD.LOD <= 0 || wholeLOD.LOD <= bufLOD.LOD {
		t.Fatalf("expected whole milk LOD (%v) > buffer LOD (%v)", wholeLOD.LOD, bufLOD.LOD)
	}
	if math.Abs(bufLOD.Threshold-(bufLOD.BlankMean+3*bufLOD.BlankSD)) > 1e-9 {
		t.Fatalf("threshold mismatch")
	}
}

func TestSensorSweepAndMatrixParsing(t *testing.T) {
	p := defaultSensorParams()
	pts := simulateSensorSweep(p, 0.1, 4, 1000, 8, 5, 7)
	if len(pts) != 8 {
		t.Fatalf("sweep length = %d, want 8", len(pts))
	}
	if pts[0].Drug != 0 {
		t.Fatalf("first sweep drug = %v, want 0", pts[0].Drug)
	}
	if pts[len(pts)-1].Drug > 1000.001 {
		t.Fatalf("last sweep drug = %v, want <= 1000", pts[len(pts)-1].Drug)
	}
	for _, pt := range pts {
		if math.IsNaN(pt.GFP) || math.IsNaN(pt.Noiseless) || math.IsNaN(pt.Mean) || math.IsNaN(pt.SD) {
			t.Fatalf("NaN in sweep point %+v", pt)
		}
		if pt.Noiseless < 0 || pt.Noiseless > p.Saturation {
			t.Fatalf("noiseless signal out of range: %v", pt.Noiseless)
		}
	}
	if got := simulateSensorSweep(p, 0, 4, 100, 2, 1, 1); len(got) != 24 {
		t.Fatalf("points=2 should fall back to 24, got %d", len(got))
	}
	cases := []struct {
		in   string
		want float64
	}{
		{"buffer", 0}, {"1:10", 0.1}, {"1:4", 0.25}, {"whole", 1}, {"milk", 1}, {"0.5", 0.5},
	}
	for _, c := range cases {
		got, _, err := parseSensorMatrix(c.in)
		if err != nil || math.Abs(got-c.want) > 1e-9 {
			t.Fatalf("parseSensorMatrix(%q) = %v, %v; want %v", c.in, got, err, c.want)
		}
	}
	if _, _, err := parseSensorMatrix("1:0"); err == nil {
		t.Fatalf("expected error for invalid matrix")
	}
}
