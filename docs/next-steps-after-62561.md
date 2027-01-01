# Next Steps After pJKR-H-tetR (#62561)

**Where we are:** we have a complete one-plasmid Tet-Off baseline (#62561), the paper analysis, the plain-language guide, a mathematical model, and a phone/PCB reader plan. Now we turn that into real work.

---

## 1. This week: mentor, lab access, and paperwork

1. **Talk to your biology teacher / mentor.** Ask:
   - Can I do BSL-1 *E. coli* K-12 work here?
   - Can the school/lab request Addgene #62561 (or is there a TetR-GFP plasmid already in the lab)?
   - Who approves ordering DNA, competent cells, antibiotics, and doxycycline/aTc standards?
   - Is there a plate reader or fluorescence reader I can use?
2. **Do not order Addgene #62561 yourself.** It is $94 academic/nonprofit plus shipping, usually requires an institutional account and a material transfer agreement (MTA). Your mentor/lab should place the order.
3. **Write a one-page proposal** with: question, hypothesis, circuit, controls, protocol, budget, safety. Bring it to the mentor meeting.
4. **Start a dated lab notebook** (paper or electronic) and a folder for raw data/photos.

---

## 2. Benchling: annotate the baseline map

1. Import references/pJKR-H-tetR-addgene-62561.gbk into Benchling (or SnapGene Viewer).
2. Add the missing **proB promoter** annotation upstream of TetR (the paper says proB + strong RBS gaaataaggaggtaatacaa drives TetR).
3. Verify:
   - two tetO operators overlapping PLtetO-1
   - sfGFP downstream of PLtetO-1
   - TetR CDS + RBS + T7 terminator
   - pUC origin + AmpR
4. Export the annotated GenBank and save a map for your notebook.

---

## 3. Baseline experiment plan

### Materials to check/order through mentor

- Chemically competent *E. coli* DH5alpha or K-12 (BSL-1)
- LB liquid medium and LB agar plates
- Ampicillin or carbenicillin (the plasmid carries AmpR; paper used carbenicillin)
- Sterile tubes, pipette tips, spreaders, glycerol
- aTc (positive control), doxycycline and/or tetracycline standards
- 96-well plates or cuvettes; plate reader or your phone/PCB reader
- Bleach/autoclave waste disposal

### Experiment 1: transform and select

1. Transform competent cells with #62561 plasmid DNA.
2. Include a no-DNA control on the same antibiotic plate.
3. Grow overnight at 37 °C; pick a colony; grow liquid culture with antibiotic.
4. Make a glycerol stock.
5. Verify the plasmid (colony PCR/restriction digest if available; Sanger sequencing if possible).

### Experiment 2: aTc positive control

1. Grow overnight; dilute 1:100 into fresh LB; grow 4 h at 37 °C with shaking.
2. Add aTc at several concentrations in triplicate; include no-drug blank.
3. Measure fluorescence and OD600 over time (e.g., every 10–15 min for 8–15 h).
4. Normalize fluorescence to OD600 (AFU/OD600).
5. Confirm OFF (no drug) vs ON (aTc) and estimate fold induction.

### Experiment 3: doxycycline/tetracycline dose-response

Repeat with doxycycline and tetracycline standards across a wide concentration range. Watch for the high-dose drop caused by translation inhibition. Use the model to choose concentrations and fit a Hill curve.

### Experiment 4: milk matrix

Test buffer vs 1:10 milk vs 1:4 milk vs whole milk (grocery-store milk only). Try dilution/centrifugation/filtration. Include milk-only blanks and no-drug controls. Estimate LOD and recovery.

---

## 4. Hardware in parallel

1. Build a breadboard prototype: 470 nm LED + constant-current driver, emission filter, photodiode + transimpedance amplifier + ADC, dark box, reference photodiode.
2. Validate with a fluorescein or GFP standard curve before using cells.
3. Compare phone/PCB readings with the plate reader on the same samples.
4. Only then design the custom PCB with sealed sample chamber, MCU, logging, and calibration.

---

## 5. First “own DNA” variant

After the baseline works, design one variant in Benchling:

- **Low-copy SC101 version** (same circuit, lower copy number) — test leak/noise vs signal.
- Or swap the TetR promoter/RBS or add an extra tetO.

Order a gene fragment or cloned plasmid through your mentor/lab; sequence-verify; compare side by side with #62561.

---

## 6. What to measure and report

- OFF/ON fluorescence, fold induction, basal/leak
- Dose-response curve, half-maximal concentration, Hill coefficient
- Time to onset and time to max
- Replicate variability (mean +/- SD)
- LOD in buffer and milk
- Phone/PCB vs plate reader comparison
- Limitations and what failed

---

## 7. Do not do

- Do not order DNA or fabricate PCBs before mentor/safety approval.
- Do not use tetracycline resistance as the plasmid selection marker.
- Do not release engineered cells into the environment.
- Do not skip controls or replicates.
- Do not test clinical or raw unknown milk samples.
