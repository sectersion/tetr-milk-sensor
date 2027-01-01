# Phone-Readable TetR-GFP Sensor: MVP Design and Publishable Artifact

**Core question:** Can a low-cost, phone-readable fluorescence setup detect GFP from a TetR-based E. coli sensor when tetracycline or doxycycline is present in milk?

**Short answer:** Yes, this is realistic — but the hard part is not “can a phone see green light.” The hard part is making the signal **specific, reproducible, and quantified** against milk background and against a standard plate reader. That is also where the publishable contribution is.

---

## 1. What is already possible

Low-cost phone fluorescence detection is established:

- Schaefer et al. (2023) built a smartphone fluorescence microscope from components costing under about $50 (https://pmc.ncbi.nlm.nih.gov/articles/PMC9998573/).
- A paper-based fluorescence assay read with a phone camera measured fluorescein from about 250 nM to 4 µM (https://pmc.ncbi.nlm.nih.gov/articles/PMC3904390/).
- A smartphone-camera system for 96-well plates detected fluorescein down to about 1 nM and GFP-expressing yeast, and compared results with a plate reader (IEEE Sensors, 2016; https://doi.org/10.1109/icsens.2016.7808864).
- Tetracycline whole-cell biosensors and GFP-based antibiotic bioassays in milk already exist. One GFP inhibition bioassay reported a tetracycline limit of detection of about 33 µg/L in milk (https://doi.org/10.1111/1750-3841.14996).

**What this means for you:** “A phone can detect GFP” is not new. “A TetR-GFP sensor detects doxycycline in milk” is also not new by itself. The publishable project is the **combination and validation**: a low-cost, open phone reader + a defined TetR-GFP circuit + milk matrix testing + comparison with a plate reader + a reported limit of detection.

---

## 2. Three levels of readout (start simple)

### Level 1 — Qualitative (yes/no)

Put the sample in a dark box, shine a blue LED on it, look through a green filter with the phone camera. A green glow means GFP is present.

- Good for: proving the concept and taking demo photos.
- Weak for: publication, because “looks green” is subjective.

### Level 2 — Semi-quantitative

Lock the phone’s exposure, ISO, focus, and white balance. Take a photo of the sample and a blank under identical geometry. Measure the green channel intensity in a fixed region of interest (ImageJ, Python, or a small Go tool). Report **green/blank ratio** or **green minus blank**.

- Good for: a science-fair or first paper if calibrated with GFP or fluorescein standards.
- Needs: fixed dark box, fixed phone position, fixed light source, replicates, and a standard curve.

### Level 3 — Quantitative and validated

Do Level 2, then:

- Measure a **GFP standard curve** (known concentrations) or a fluorescein standard curve.
- Compare phone readings with a **plate reader** (the standard lab instrument) on the same samples.
- Test **buffer vs skim milk vs whole milk**.
- Report **limit of detection (LOD)**: the lowest concentration distinguishable from blank, usually blank mean + 3× standard deviation of blank.
- Report **dynamic range**, **replicate variability**, and **cross-reactivity** with other antibiotics.

This is the level that can become a real paper.

---

## 3. Device design: the dark-box phone reader

### Optical path

1. **Blue LED (~470 nm)** shines through an **excitation filter** (blue bandpass) onto the sample.
2. **Sample** contains GFP (from cells or cell-free reaction). GFP absorbs blue light and emits green light (~509 nm).
3. **Emission filter** (green bandpass or long-pass >500 nm) sits in front of the phone camera. It blocks the blue excitation light and lets green fluorescence through.
4. **Phone camera** images the sample in a **light-tight box** with fixed geometry.
5. **Analysis** measures green channel intensity in a fixed region of interest.

### Parts (rough)

- Cardboard or 3D-printed light-tight box, painted matte black inside.
- Phone mount that fixes the camera distance and angle.
- Blue LED (470 nm) + resistor + battery/power bank; maybe a diffuser to make illumination even.
- Excitation filter (optional if LED is narrow enough, but better for reproducibility).
- Emission filter: green bandpass or long-pass filter; must block blue light.
- Sample holder: 1.5 mL tube, cuvette, or 96-well plate; keep the same type for every experiment.
- Black cloth/tape to seal light leaks.
- Optional: a second reference channel or a small white reference card for normalizing phone exposure.

**Cost reality:** the phone is already owned; optics and box can be tens of dollars. Biological reagents (cell-free kit, plasmid, competent cells, drug standards) are the larger cost. Check current prices with your mentor before ordering.

### Phone settings

- Use manual/pro mode if available: fixed ISO, shutter speed, focus, and white balance.
- Turn off flash and HDR.
- Do not change zoom or distance between samples.
- If possible, save RAW/DNG images; otherwise use the highest-quality JPEG.
- Take dark-frame (lights off) and blank-frame (sample with no GFP) images every session.

### What can go wrong

- **Blue light leaks into the camera** → green channel looks bright even with no GFP. Fix with a proper emission filter and light-tight box.
- **Milk scatters light and autofluoresces** → use blank milk, dilution, centrifugation/filtration, and blank subtraction.
- **Phone auto-exposure changes between photos** → lock settings; normalize with a reference.
- **Camera saturation** → keep the brightest sample below saturation; use fixed exposure and/or dilution series.
- **LED heating or battery drift** → let the LED warm up; keep geometry fixed; take repeated blank readings.

---

## 4. Biological design and the big caveat

### Circuit

- **TetR gene** expressed from a constitutive promoter (always ON).
- **GFP gene** controlled by a promoter with **tetO** operators.
- No drug → TetR binds tetO → GFP OFF.
- Doxycycline/tetracycline → binds TetR → TetR releases tetO → GFP ON.

Use a bright GFP variant (e.g., sfGFP or GFPmut3) and a low/medium-copy plasmid. Start with a **cell-free transcription/translation kit** if possible; then *E. coli* K-12 with mentor approval.

### The caveat you must test

Tetracycline and doxycycline are **antibiotics that inhibit the bacterial ribosome** — the same translation machinery that makes GFP. At high drug concentrations, GFP production can be inhibited even though TetR releases the promoter. That can make the dose-response **bell-shaped**: GFP rises at low drug concentrations, then falls at high concentrations.

This is not a reason to quit. It is a real design constraint and a good thing to measure:

- Test a wide concentration range (low to high) and look for the peak.
- Measure at multiple time points.
- Use **aTc** (anhydrotetracycline, a non-antibiotic TetR inducer) as a positive control that does not inhibit translation the same way.
- Compare cell-free vs whole-cell behavior.
- Report the usable detection range honestly; do not claim a linear response if it is bell-shaped.

---

## 5. Experimental plan

### Phase 1 — Bench-test the phone reader (no biology)

- Build the dark box.
- Test with a green LED or green fluorescent paper to check light leaks and filter blocking.
- Take photos at fixed settings; measure green channel in ImageJ/Python/Go.
- Show that blank (no green) and green sample are clearly separated.

### Phase 2 — Standard curve

- Use a GFP standard or fluorescein standard (fluorescein is cheap and has similar green emission; check safety with mentor).
- Prepare a dilution series; measure with phone and plate reader.
- Plot phone signal vs concentration; find LOD and saturation point.

### Phase 3 — Cell-free sensor

- Use a cell-free kit + TetR-GFP plasmid DNA.
- Add buffer only, doxycycline standards, and aTc positive control.
- Measure GFP over time with the phone reader and, if available, plate reader.
- Include no-DNA and no-drug controls.

### Phase 4 — E. coli K-12 sensor (with mentor approval)

- Transform *E. coli* K-12 with the plasmid; select on agar with the correct antibiotic.
- Grow liquid cultures; induce with doxycycline/tetracycline standards.
- Measure GFP with phone and plate reader.
- Test at least 3 biological replicates.

### Phase 5 — Milk matrix

- Use grocery-store milk: skim, whole, maybe lactose-free.
- Spike known doxycycline concentrations into milk and into buffer.
- Try simple prep: dilution, centrifugation, filtration; compare recovery.
- Include milk-only blank (no cells, no drug) and milk + cells (no drug).
- Report whether milk changes LOD, slope, or background.

### Phase 6 — Analysis and paper

- Figures: device photo/schematic, standard curve, dose-response, time course, milk vs buffer, phone vs plate reader.
- Statistics: mean ± SD, LOD, coefficient of variation, correlation (R²).
- Write IMRaD paper; include limitations and safety.
- Publish hardware/software/protocol openly (GitHub/OSF) so others can repeat it.

---

## 6. What makes this publishable

A strong paper needs a clear, honest contribution. Possible framing:

> “A low-cost smartphone fluorescence reader for a TetR-GFP whole-cell biosensor: detection of doxycycline in milk and comparison with a plate reader.”

Novelty comes from:

- **Low-cost open hardware** with a documented bill of materials and build instructions.
- **Quantitative validation** against a plate reader, not just “we saw green.”
- **Milk matrix data**: LOD and recovery in real milk vs buffer.
- **Honest biological characterization**, including the tetracycline translation-inhibition effect.
- **Reproducibility**: open protocol, raw images, analysis code, and controls.

You do **not** need a new protein or a new genetic part. You need a well-controlled measurement and a clear question.

---

## 7. Safety

- *E. coli* K-12 only, BSL-1, with teacher/mentor approval.
- No clinical samples, no pathogens, no toxins, no self-experimentation.
- Grocery-store milk only; do not test raw milk from unknown sources.
- Handle doxycycline/tetracycline standards as chemicals; gloves, no skin contact, chemical waste disposal.
- Keep liquids away from the phone; seal sample tubes; clean the box after use.
- Get written approval before any wet-lab work.

---

## 8. What to do next

1. Write a one-page question and hypothesis around the **phone reader**, not just the sensor.
2. Sketch the dark-box optical path and list parts.
3. Test your phone’s manual camera settings in a dark room with a green LED.
4. Ask your teacher/mentor: “Can we test a cell-free TetR-GFP reaction and compare a phone reader with a plate reader?”
5. Order nothing until your mentor approves the biological parts and safety plan.

---

## 9. Simulation in this repo

- `make sensor` prints a dose-response table and estimated LOD for buffer, 1:10 milk, 1:4 milk, and whole milk.
- `tetr-sensor --csv --matrix 1:10 --max 1000` exports a curve for plotting or fitting.
- Open `viz/sensor-sim.html` for an interactive version with sliders for drug concentration, milk dilution, and incubation time.

The model is illustrative: it shows the TetR switch, the high-dose translation-inhibition caveat, milk background/scattering/binding, and phone noise. Fit the parameters to real plate-reader and phone measurements before making claims.

## 10. Key references to read

- Schaefer et al. (2023), low-cost smartphone fluorescence microscope: https://pmc.ncbi.nlm.nih.gov/articles/PMC9998573/
- Phone-based fluorescence assay with paper microfluidics: https://pmc.ncbi.nlm.nih.gov/articles/PMC3904390/
- Smartphone camera fluorescence detection compared with a plate reader: https://doi.org/10.1109/icsens.2016.7808864
- GFP-based antibiotic bioassay in milk: https://doi.org/10.1111/1750-3841.14996
- Addgene and iGEM Registry for TetR/tetO/GFP parts.
