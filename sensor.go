package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

// sensorParams is a deliberately small, illustrative model of a TetR-GFP
// whole-cell sensor read by a phone camera. The numbers are starting guesses
// for teaching and experimental design, not fitted measurements.
type sensorParams struct {
	Leak       float64 // OFF-state promoter activity (0..1)
	Max        float64 // fully induced promoter activity (0..1)
	KdTet      float64 // doxycycline/tetracycline concentration at half activation (ug/L)
	HillTet    float64 // cooperativity of TetR release
	IC50Trans  float64 // drug concentration that halves translation (ug/L)
	HillTrans  float64 // cooperativity of ribosome inhibition
	Alpha      float64 // GFP production rate (AU/h)
	Gamma      float64 // GFP decay/dilution rate (1/h)
	MilkBg     float64 // milk autofluorescence/background at fraction 1 (phone units)
	MilkAtten  float64 // scattering attenuation per milk fraction
	MilkBind   float64 // drug binding/sequestration per milk fraction
	MilkNoise  float64 // extra noise from milk at fraction 1 (phone units)
	Offset     float64 // camera dark/offset signal
	Gain       float64 // phone green-channel gain per GFP AU
	Noise      float64 // buffer phone noise (phone units, 1 SD)
	Saturation float64 // phone green-channel ceiling
}

func defaultSensorParams() sensorParams {
	return sensorParams{
		Leak:       0.03,
		Max:        1.0,
		KdTet:      15.0,
		HillTet:    1.6,
		IC50Trans:  900.0,
		HillTrans:  2.0,
		Alpha:      0.55,
		Gamma:      0.35,
		MilkBg:     22.0,
		MilkAtten:  0.55,
		MilkBind:   0.8,
		MilkNoise:  3.0,
		Offset:     6.0,
		Gain:       150.0,
		Noise:      1.2,
		Saturation: 255.0,
	}
}

func sensorHill(x, k, n float64) float64 {
	if x <= 0 {
		return 0
	}
	if k <= 0 {
		return 1
	}
	if n <= 0 {
		n = 1
	}
	r := math.Pow(x/k, n)
	return r / (1 + r)
}

func (p sensorParams) promoterActivity(drug float64) float64 {
	if drug <= 0 {
		return clampFloat(p.Leak, 0, 1)
	}
	a := p.Leak + (p.Max-p.Leak)*sensorHill(drug, p.KdTet, p.HillTet)
	return clampFloat(a, 0, 1)
}

func (p sensorParams) translationActivity(drug float64) float64 {
	if drug <= 0 || p.IC50Trans <= 0 {
		return 1
	}
	t := 1.0 / (1.0 + math.Pow(drug/p.IC50Trans, p.HillTrans))
	return clampFloat(t, 0, 1)
}

func (p sensorParams) effectiveDrug(drug, milkFraction float64) float64 {
	mf := clampFloat(milkFraction, 0, 1)
	if p.MilkBind <= 0 {
		return drug
	}
	return drug / (1.0 + p.MilkBind*mf)
}

func (p sensorParams) gfpAtTime(drug, milkFraction, hours float64) float64 {
	if hours <= 0 {
		return 0
	}
	d := p.effectiveDrug(drug, milkFraction)
	prod := p.Alpha * p.promoterActivity(d) * p.translationActivity(d)
	if p.Gamma <= 0 {
		return prod * hours
	}
	return (prod / p.Gamma) * (1.0 - math.Exp(-p.Gamma*hours))
}

func (p sensorParams) phoneNoiseSigma(milkFraction float64) float64 {
	mf := clampFloat(milkFraction, 0, 1)
	return p.Noise + p.MilkNoise*mf
}

func (p sensorParams) phoneSignalNoiseless(drug, milkFraction, hours float64) float64 {
	mf := clampFloat(milkFraction, 0, 1)
	g := p.gfpAtTime(drug, mf, hours)
	s := p.Offset + p.Gain*g*math.Exp(-p.MilkAtten*mf) + p.MilkBg*mf
	return clampFloat(s, 0, p.Saturation)
}

func (p sensorParams) phoneSignal(drug, milkFraction, hours float64, rng *rand.Rand) float64 {
	s := p.phoneSignalNoiseless(drug, milkFraction, hours)
	if rng != nil {
		s += p.phoneNoiseSigma(milkFraction) * rng.NormFloat64()
	}
	return clampFloat(s, 0, p.Saturation)
}

func sensorSampleStats(p sensorParams, drug, milkFraction, hours float64, replicates int, seed int64) (mean, sd float64) {
	if replicates < 1 {
		replicates = 1
	}
	rng := rand.New(rand.NewSource(seed))
	vals := make([]float64, replicates)
	for i := range vals {
		vals[i] = p.phoneSignal(drug, milkFraction, hours, rng)
	}
	mean = 0
	for _, v := range vals {
		mean += v
	}
	mean /= float64(len(vals))
	if len(vals) < 2 {
		return mean, 0
	}
	for _, v := range vals {
		d := v - mean
		sd += d * d
	}
	sd = math.Sqrt(sd / float64(len(vals)-1))
	return mean, sd
}

type sensorLODResult struct {
	LOD       float64
	BlankMean float64
	BlankSD   float64
	Threshold float64
	OK        bool
}

func estimateSensorLOD(p sensorParams, milkFraction, hours float64, replicates int, seed int64) sensorLODResult {
	if replicates < 2 {
		replicates = 20
	}
	blankMean, blankSD := sensorSampleStats(p, 0, milkFraction, hours, replicates, seed)
	res := sensorLODResult{
		BlankMean: blankMean,
		BlankSD:   blankSD,
		Threshold: blankMean + 3*blankSD,
	}
	// Scan upward on the rising limb; the model can be bell-shaped because the
	// same drug that releases TetR can also inhibit translation at high doses.
	const minD = 0.01
	const maxD = 100000.0
	const n = 4000
	prevD := 0.0
	for i := 1; i <= n; i++ {
		d := minD * math.Pow(maxD/minD, float64(i-1)/float64(n-1))
		s := p.phoneSignalNoiseless(d, milkFraction, hours)
		if s >= res.Threshold {
			// Refine between prevD and d in log space.
			lo, hi := prevD, d
			if lo <= 0 {
				lo = minD * 1e-6
			}
			for j := 0; j < 40; j++ {
				mid := math.Sqrt(lo * hi)
				if p.phoneSignalNoiseless(mid, milkFraction, hours) >= res.Threshold {
					hi = mid
				} else {
					lo = mid
				}
			}
			res.LOD = hi
			res.OK = true
			return res
		}
		prevD = d
	}
	return res
}

type sensorPeak struct {
	Drug   float64
	Signal float64
}

func findSensorPeak(p sensorParams, milkFraction, hours, maxDrug float64) sensorPeak {
	if maxDrug <= 0 {
		maxDrug = 5000
	}
	const minD = 0.01
	const n = 3000
	best := sensorPeak{Drug: 0, Signal: p.phoneSignalNoiseless(0, milkFraction, hours)}
	for i := 1; i <= n; i++ {
		d := minD * math.Pow(maxDrug/minD, float64(i-1)/float64(n-1))
		s := p.phoneSignalNoiseless(d, milkFraction, hours)
		if s > best.Signal {
			best = sensorPeak{Drug: d, Signal: s}
		}
	}
	return best
}

type sensorSweepPoint struct {
	Drug        float64
	Promoter    float64
	Translation float64
	GFP         float64
	Noiseless   float64
	Mean        float64
	SD          float64
}

func simulateSensorSweep(p sensorParams, milkFraction, hours, maxDrug float64, points, replicates int, seed int64) []sensorSweepPoint {
	if points < 3 {
		points = 24
	}
	if replicates < 1 {
		replicates = 20
	}
	if maxDrug <= 0 {
		maxDrug = 2000
	}
	mf := clampFloat(milkFraction, 0, 1)
	out := make([]sensorSweepPoint, 0, points)
	rng := rand.New(rand.NewSource(seed))
	const minD = 0.1
	for i := 0; i < points; i++ {
		var d float64
		if i == 0 {
			d = 0
		} else {
			d = minD * math.Pow(maxDrug/minD, float64(i-1)/float64(points-2))
		}
		eff := p.effectiveDrug(d, mf)
		pt := sensorSweepPoint{
			Drug:        d,
			Promoter:    p.promoterActivity(eff),
			Translation: p.translationActivity(eff),
			GFP:         p.gfpAtTime(d, mf, hours),
			Noiseless:   p.phoneSignalNoiseless(d, mf, hours),
		}
		var mean, sd float64
		if replicates == 1 {
			mean, sd = pt.Noiseless, 0
		} else {
			vals := make([]float64, replicates)
			for j := range vals {
				vals[j] = p.phoneSignal(d, mf, hours, rng)
			}
			for _, v := range vals {
				mean += v
			}
			mean /= float64(len(vals))
			for _, v := range vals {
				diff := v - mean
				sd += diff * diff
			}
			sd = math.Sqrt(sd / float64(len(vals)-1))
		}
		pt.Mean, pt.SD = mean, sd
		out = append(out, pt)
	}
	return out
}

func parseSensorMatrix(s string) (fraction float64, label string, err error) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "", "buffer", "none", "0":
		return 0, "buffer", nil
	case "whole", "milk", "whole milk", "1":
		return 1, "whole milk", nil
	}
	if strings.HasPrefix(s, "1:") || strings.HasPrefix(s, "1/") {
		part := s[2:]
		n, perr := strconv.ParseFloat(part, 64)
		if perr != nil || n <= 0 {
			return 0, "", fmt.Errorf("invalid matrix %q (try buffer, 1:10, 1:4, or whole)", s)
		}
		f := 1.0 / n
		if f > 1 {
			f = 1
		}
		return f, fmt.Sprintf("1:%g milk", n), nil
	}
	if f, perr := strconv.ParseFloat(s, 64); perr == nil && f >= 0 && f <= 1 {
		if f == 0 {
			return 0, "buffer", nil
		}
		if f == 1 {
			return 1, "whole milk", nil
		}
		return f, fmt.Sprintf("%.0f%% milk", f*100), nil
	}
	return 0, "", fmt.Errorf("invalid matrix %q (try buffer, 1:10, 1:4, or whole)", s)
}

func sensorMatrixLabel(mf float64) string {
	if mf <= 0 {
		return "buffer"
	}
	if mf >= 1 {
		return "whole milk"
	}
	return fmt.Sprintf("1:%.0f milk", 1.0/mf)
}

func cmdSensor(args []string) error {
	positional, flags, err := splitArgs(args, map[string]bool{
		"matrix": true, "hours": true, "max": true, "points": true, "replicates": true, "seed": true,
	})
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return fmt.Errorf("sensor takes no positional arguments")
	}
	matrix := flags["matrix"]
	if matrix == "" {
		matrix = "buffer"
	}
	mf, label, err := parseSensorMatrix(matrix)
	if err != nil {
		return err
	}
	hours, err := floatFlag(flags, "hours", 4)
	if err != nil {
		return err
	}
	maxDrug, err := floatFlag(flags, "max", 2000)
	if err != nil {
		return err
	}
	points, err := intFlag(flags, "points", 24)
	if err != nil {
		return err
	}
	replicates, err := intFlag(flags, "replicates", 20)
	if err != nil {
		return err
	}
	seed, err := intFlag(flags, "seed", 1)
	if err != nil {
		return err
	}
	if hours <= 0 {
		return fmt.Errorf("flag -hours must be positive")
	}
	if maxDrug <= 0 {
		return fmt.Errorf("flag -max must be positive")
	}
	p := defaultSensorParams()

	if hasFlag(flags, "csv") {
		pts := simulateSensorSweep(p, mf, hours, maxDrug, points, replicates, int64(seed))
		var sb strings.Builder
		sb.WriteString("drug_ug_L,milk_fraction,promoter_activity,translation_activity,gfp_au,phone_noiseless,phone_mean,phone_sd\n")
		for _, pt := range pts {
			fmt.Fprintf(&sb, "%.4f,%.4f,%.5f,%.5f,%.5f,%.4f,%.4f,%.4f\n",
				pt.Drug, mf, pt.Promoter, pt.Translation, pt.GFP, pt.Noiseless, pt.Mean, pt.SD)
		}
		_, err := os.Stdout.WriteString(sb.String())
		return err
	}

	fmt.Println("=== tetr-sensor: TetR-GFP phone readout ===")
	fmt.Println("model: illustrative parameters; fit them to lab data before trusting the numbers")
	fmt.Printf("matrix: %s (milk fraction %.3f), time %.1f h, replicates %d, seed %d\n", label, mf, hours, replicates, seed)
	fmt.Println()
	fmt.Println("--- dose-response ---")
	fmt.Printf("%-12s %10s %12s %10s %14s %18s\n", "drug(ug/L)", "promoter", "translation", "GFP(AU)", "phone(no noise)", "phone(mean +/- SD)")
	tableDrugs := []float64{0, 1, 10, 33, 100, 300, 1000, 2000}
	for _, d := range tableDrugs {
		if d > maxDrug && d != 0 {
			continue
		}
		eff := p.effectiveDrug(d, mf)
		mean, sd := sensorSampleStats(p, d, mf, hours, replicates, int64(seed)+int64(d*1000))
		fmt.Printf("%-12.2f %10.3f %12.3f %10.3f %14.2f %10.2f +/- %-5.2f\n",
			d, p.promoterActivity(eff), p.translationActivity(eff), p.gfpAtTime(d, mf, hours), p.phoneSignalNoiseless(d, mf, hours), mean, sd)
	}
	fmt.Println()
	fmt.Println("--- detection limits (blank mean + 3 SD, rising limb) ---")
	fmt.Printf("%-14s %10s %10s %12s %12s %12s\n", "matrix", "blank", "blank SD", "LOD(ug/L)", "peak drug", "peak signal")
	for _, m := range []float64{0, 0.1, 0.25, 1} {
		lod := estimateSensorLOD(p, m, hours, replicates, int64(seed))
		peak := findSensorPeak(p, m, hours, 5000)
		lodText := "not found"
		if lod.OK {
			lodText = fmt.Sprintf("%.2f", lod.LOD)
		}
		fmt.Printf("%-14s %10.2f %10.2f %12s %12.2f %12.2f\n",
			sensorMatrixLabel(m), lod.BlankMean, lod.BlankSD, lodText, peak.Drug, peak.Signal)
	}
	fmt.Println()
	fmt.Println("--- what to notice ---")
	fmt.Println("1. The promoter turns ON as drug rises, but translation turns OFF at high drug:")
	fmt.Println("   the GFP/phone curve can be bell-shaped, not simply 'more drug = more green'.")
	fmt.Println("2. Milk raises background and lowers the signal; test buffer, 1:10 milk, and whole milk.")
	fmt.Println("3. LOD is the lowest concentration above blank + 3 SD on the rising limb; it is not a detection guarantee.")
	fmt.Println("4. Run 'tetr-sensor --csv --matrix 1:10' to export a curve for plotting or model fitting.")
	return nil
}
