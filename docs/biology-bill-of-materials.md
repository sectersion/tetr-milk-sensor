# Biology Bill of Materials (BOM)

This is the shopping/borrowing list for the baseline #62561 TetR-GFP experiment. **Check school/lab stock first** — most of the expensive items are reusable lab equipment, not consumables.

---

## 1. Core biological materials

| Item | Purpose | Quantity | Likely source | Rough cost / notes |
| --- | --- | --- | --- | --- |
| pJKR-H-tetR plasmid (Addgene #62561) | TetR + PLtetO-1 + sfGFP baseline sensor | 1 tube | Addgene via school/lab (MTA) or lab gift | ~$94 academic + shipping; requires institutional account |
| Chemically competent E. coli K-12 / DH5alpha | Host cells for transformation | 1–2 tubes (or lab-made) | School/lab stock; commercial | ~$50–$150 commercial; lab-made cheaper; check school |
| LB liquid medium | Grow cells | ~500 mL–1 L | School/lab | Often stocked; ~$10–$30 |
| LB agar plates + ampicillin/carbenicillin | Select transformants | ~20 plates | School/lab | Often stocked; antibiotic ~$10–$30 |
| Ampicillin or carbenicillin | Plasmid selection (AmpR) | small stock | School/lab | Use carbenicillin if available; ampicillin degrades |
| Sterile glycerol + cryovials | Glycerol stocks at -80 C | small | School/lab | Often stocked |
| aTc (anhydrotetracycline) | Positive control for TetR | small stock | School/lab or vendor | Light-sensitive; follow storage/handling |
| Doxycycline standard | Milk analyte test | small stock | School/lab or vendor | Chemical safety; protect from light |
| Tetracycline standard | Milk analyte test | small stock | School/lab or vendor | Chemical safety; protect from light |
| Grocery-store milk (skim/whole) | Matrix test | 1 carton | Grocery store | Grocery-store milk only; no raw unknown milk |

---

## 2. Consumables

| Item | Purpose | Quantity | Likely source | Rough cost / notes |
| --- | --- | --- | --- | --- |
| Micropipette tips (P10, P200, P1000) | Liquid handling | 1–2 boxes each | School/lab | Often stocked; sterile tips if possible |
| 1.5 mL microcentrifuge tubes | DNA/cells/dilutions | 1–2 bags | School/lab | Often stocked |
| 15 mL / 50 mL tubes | Cultures/dilutions | 1 bag | School/lab | Often stocked |
| 96-well plates (black clear-bottom or clear) | Fluorescence/OD600 | 10–20 | School/lab | Check plate reader compatibility |
| Cuvettes (if no plate reader) | Fluorescence/OD600 | 50–100 | School/lab | Check excitation/emission range |
| Sterile filters/syringes (0.22 µm) | Milk/sample prep (optional) | small | School/lab | Only if mentor approves |
| Petri dishes | Plates | 20 | School/lab | Often stocked |
| Spreaders/loops | Plating | 10 | School/lab | Often stocked |
| Gloves, lab coat, bleach, biohazard bags | Safety | lab stock | School/lab | Required |

---

## 3. Reusable equipment (do not buy; borrow/use school)

| Equipment | Purpose | Notes |
| --- | --- | --- |
| Micropipettes (P10, P200, P1000) | Liquid handling | School lab |
| Incubator/shaker at 37 C | Grow cells | School lab |
| Plate reader (fluorescence ex ~485/em ~528, OD600) | Measure GFP/OD600 | School lab or partner lab; key for comparison |
| Spectrophotometer (OD600) | Cell density if no plate reader | School lab |
| Centrifuge/microcentrifuge | Spin down cells/samples | School lab |
| Vortex | Mix | School lab |
| 42 C water bath/heat block | Heat-shock transformation | School lab |
| Ice bucket | Transformation | School lab |
| Autoclave or bleach station | Waste | School lab |
| -20 C / -80 C freezer | Reagents/glycerol stocks | School lab |
| pH meter/balance (if making media) | Media prep | School lab |
| Bunsen burner/sterile hood | Sterile technique | School lab |

---

## 4. Optional / later

| Item | Purpose | Rough cost | When |
| --- | --- | --- | --- |
| Cell-free transcription/translation kit | Make GFP without living cells; paper-strip idea | ~$100–$500 | Later, if mentor/lab supports |
| Fluorescein or purified GFP standard | Reader calibration | small | With PCB/phone validation |
| DNA sequencing | Verify plasmid | small per-sample fee | Through lab/core |
| 96-well black plates | Better fluorescence background | ~$20–$60 | If school has clear plates only |
| Milk dilution/filtration supplies | Milk prep | small | With mentor approval |

---

## 5. Reader/hardware BOM (separate)

See docs/pcb-reader-design-brief.md. Main items:

- PCB fabrication: Hack Club (time-lapse requirement)
- MCU dev board (RP2040/ESP32/STM32)
- 16-bit ADC breakout
- Photodiode + transimpedance amplifier module
- 470 nm LED + constant-current driver
- Excitation filter (~470 nm bandpass) and green emission filter (~510–530 nm bandpass or >500 nm long-pass)
- Reference photodiode
- Temperature sensor
- Display/SD/USB
- Enclosure/dark box + sample holder (3D print or cardboard prototype)
- USB/battery power

---

## 6. Priority order

### First — find around the school/lab

- Micropipettes, tips, tubes, plates, cuvettes, incubator, plate reader, centrifuge, LB, antibiotics, gloves, bleach.
- Ask your teacher what the school already has before buying anything.

### Second — ask mentor/school to order

- Addgene #62561 (or a lab gift plasmid).
- Competent cells if the school does not make them.
- aTc/doxycycline/tetracycline standards if not in stock.

### Third — buy only after mentor approval

- 96-well fluorescence plates/cuvettes if needed.
- Cell-free kit (later).
- PCB components/filters (Hack Club/school electronics budget).

---

## 7. Budget tiers

- **Tier 0 ($0):** proposal, Benchling map, PCB design, simulation, borrow school equipment.
- **Tier 1 (~$100–$300):** plasmid + consumables, assuming school has equipment.
- **Tier 2 (~$50–$200+):** reader modules/filters/enclosure; PCB fab via Hack Club.
- **Tier 3:** cell-free kit, sequencing, integrated PCB Rev B.

Prices are rough and change; get current quotes. The biggest “cost” is usually mentor/lab time, not the plasmid.
