# Project Summary and Working Abstract

**Status:** Proposal / pre-data. No wet-lab results yet. Do not write results you have not measured.

---

## 1. Working title

**A Low-Cost Fluorometer for a TetR-GFP E. coli Biosensor to Detect Doxycycline/Tetracycline Residues in Milk**

Alternative title if the reader is the main focus:

**An Open-Source PCB Fluorometer for a Whole-Cell TetR-GFP Antibiotic Sensor in Milk**

---

## 2. One-sentence question

Can a low-cost, open-source fluorometer read a TetR-GFP *E. coli* K-12 biosensor to detect doxycycline/tetracycline in milk at relevant concentrations, and how does it compare with a standard plate reader?

---

## 3. Background and gap

- Tetracycline/doxycycline are antibiotics used in livestock and medicine; residues in milk are a food-safety concern.
- Existing tests (ELISA, lateral-flow strips, LC-MS) exist but can be costly or lab-bound.
- TetR/tetO-GFP biosensors already exist (e.g., pJKR-H-tetR, Addgene #62561), so building the circuit is not the novel part.
- What is missing for a low-cost food-safety application: a **quantitative, validated, low-cost reader** and **milk matrix data** (detection limit, interference, reproducibility) compared with a standard plate reader.

---

## 4. Hypothesis

A TetR-GFP *E. coli* K-12 sensor will produce doxycycline/tetracycline-dependent GFP fluorescence in buffer and diluted milk, and a low-cost PCB fluorometer (470 nm LED, green emission filter, photodiode + transimpedance amplifier + ADC, dark chamber) will quantify that fluorescence with a limit of detection and reproducibility suitable for a proof-of-concept food-safety assay, compared with a plate reader.

---

## 5. Approach

1. **Baseline circuit:** Addgene #62561 (pJKR-H-tetR): TetR driven by the proB promoter; GFP driven by the TetR-repressed PLtetO-1 promoter with two tetO operators; pUC high-copy origin; AmpR; *E. coli* DH5alpha/K-12.
2. **Reader:** custom PCB fluorometer with:
   - 470 nm blue LED + constant-current driver
   - excitation filter
   - sealed, light-tight sample chamber
   - green emission filter (blocks blue excitation)
   - photodiode + transimpedance amplifier + ADC
   - reference photodiode to normalize LED drift
   - microcontroller, temperature sensor, logging/display
3. **Assay:** grow cells, induce with aTc (positive control), doxycycline, or tetracycline; measure fluorescence and OD600 over time; normalize AFU/OD600.
4. **Milk:** buffer vs 1:10 vs 1:4 vs whole milk; test dilution/filtration/centrifugation; milk-only blanks; estimate LOD and recovery.
5. **Validation:** compare PCB reader vs plate reader on the same samples; characterize dark noise, standard curve, repeatability, drift, and milk interference.

---

## 6. Planned experiments and controls

- **Transformation/selection:** #62561 into chemically competent *E. coli* K-12/DH5alpha; ampicillin/carbenicillin plates; no-DNA control; glycerol stock; sequence verification.
- **aTc positive control:** no drug vs aTc dose-response; triplicate.
- **Doxycycline/tetracycline dose-response:** wide concentration range; watch for high-dose translation inhibition (bell-shaped response).
- **Time course:** onset and time to maximum.
- **Milk matrix:** buffer vs 1:10 vs 1:4 vs whole milk; milk-only blank; no-drug control; dilution/filtration tests.
- **Reader validation:** dark noise, blank, fluorescein/GFP standard curve, repeatability, drift, temperature; phone/PCB vs plate reader.
- **Controls:** no-plasmid cells, no-drug cells, milk-only, pUC19/no-reporter control if available.
- **Replicates:** at least 3 per condition; report mean +/- SD and LOD (blank + 3 SD).

---

## 7. Expected outcomes (not results)

- We expect GFP to increase with aTc and with doxycycline/tetracycline at low-to-moderate concentrations.
- We expect a drop at high tetracycline/doxycycline concentrations if translation inhibition dominates.
- We expect milk to raise background, scatter light, and reduce the signal; dilution should improve performance.
- We expect the PCB reader to correlate with the plate reader, with a higher LOD than the plate reader.

These are predictions, not findings. Replace this section with actual data later.

---

## 8. What is novel

- Low-cost **open-source PCB fluorometer** designed for whole-cell biosensors.
- **Milk matrix characterization** for a TetR-GFP sensor (LOD, interference, sample prep).
- **Head-to-head validation** against a plate reader.
- Honest characterization of the high-dose translation-inhibition effect and high-copy leak.

---

## 9. Safety

- *E. coli* K-12/DH5alpha only, BSL-1, with teacher/mentor approval.
- Gloves, lab coat, bleach/autoclave bacterial waste.
- Handle doxycycline/tetracycline/aTc standards as chemicals; avoid skin contact; chemical waste.
- Grocery-store milk only; no clinical or raw unknown milk.
- Sealed sample chamber; no electrical contact with milk; low-voltage electronics.
- No environmental release of engineered cells.

---

## 10. What you need from a mentor/lab

- BSL-1 bench space and approval for *E. coli* K-12 work.
- Help requesting Addgene #62561 (or a gift plasmid) and ordering competent cells/antibiotics/standards.
- Plate reader access for comparison.
- Feedback on experimental design and safety.
- If no wet lab is available: help validating the PCB reader with fluorescein/GFP standards and reviewing the proposal; wet lab can wait.

---

## 11. Rough budget

- Addgene #62561: ~$94 academic + shipping (mentor/lab account; MTA).
- Competent cells, media, plates, antibiotics, tubes/tips: roughly $100–$300 depending on what the lab already has.
- aTc/doxycycline/tetracycline standards: check vendor/lab stock.
- PCB prototype boards + components + filters + enclosure: roughly $50–$200+ depending on design.
- Plate reader access: usually free if school/lab has one; otherwise collaborate.
- Get current quotes; do not spend before mentor approval.

---

## 12. Working abstract (proposal version — no results yet)

> Tetracycline and doxycycline are antibiotics used in livestock, and their residues in milk are a food-safety concern. Existing detection methods can be expensive or lab-bound. TetR/tetO-GFP bacterial biosensors already exist, but a low-cost quantitative reader and milk-matrix validation are still needed for a field-style assay. We propose to use the complete TetR-GFP sensor pJKR-H-tetR (Addgene #62561) in non-pathogenic *E. coli* K-12 and build an open-source PCB fluorometer with a 470 nm LED, green emission filter, photodiode transimpedance amplifier, ADC, reference photodiode, and light-tight sample chamber. We will characterize the sensor with aTc, doxycycline, and tetracycline; test buffer and milk samples; and compare the PCB reader with a standard plate reader. We will report the limit of detection, reproducibility, and milk matrix effects, and we will test the prediction that high drug concentrations reduce GFP due to translation inhibition. This project is a proof of concept for a low-cost, open-source food-safety biosensor reader.

---

## 13. Abstract after data (template)

> [Background sentence]. We used [plasmid/strain] and a [reader design] to measure [analyte] in [buffer/milk]. GFP fluorescence was [describe response] with a limit of detection of [X] µg/L in buffer and [Y] µg/L in [milk type]. The PCB reader correlated with a plate reader ([R²], [slope]) and showed [repeatability/drift]. High concentrations of [drug] reduced GFP, consistent with translation inhibition. These results show [main claim] and identify [limitation/next step].

Do not fill this in until you have the data.

---

## 14. Teacher/mentor email template

> Subject: High school student looking for guidance on a TetR-GFP milk biosensor + PCB reader
>
> Dear [Name],
>
> I am a student at [school] in Austin. I have been designing a food-safety project: a non-pathogenic *E. coli* K-12 TetR-GFP biosensor for doxycycline/tetracycline residues in milk, read by a low-cost open-source PCB fluorometer. I have a baseline plasmid (Addgene #62561), a written proposal, a plasmid map analysis, a mathematical model, and a PCB design plan. I do not have a mentor yet. Would you be willing to meet for 15–20 minutes to give feedback, or point me to a teacher, lab, or program that could help me with BSL-1 lab access and a plate-reader comparison? I am happy to start with computational and hardware work while I learn.
>
> Thank you,  
> Oliver Bigbee

---

## 15. What to do before writing final abstracts

- Do not claim results you have not measured.
- For school/competition applications that require an abstract before data, submit a **project summary/proposal** clearly labeled as proposed work; check the competition rules.
- Write the final abstract after you have figures and statistics.
