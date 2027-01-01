# PCB Fluorometer Engineering Design Document

**Project:** Open-source PCB fluorometer for a TetR-GFP E. coli biosensor in buffer and milk  
**Revision:** Draft 0.1  
**Status:** Design requirements — no board fabricated yet  
**Author:** Oliver Bigbee / project notes

---

## 1. Purpose and scope

Design a low-cost, open-source fluorescence reader that measures GFP from a TetR-GFP E. coli biosensor. The reader will be used first with buffer standards, then with induced cells, then with milk samples. It must produce quantitative, repeatable readings that can be compared with a standard plate reader.

**Revision A (first fab):** modular carrier PCB that accepts off-the-shelf breakout boards, with the optical/mechanical sample holder and LED driver on the carrier.  
**Revision B (later):** integrated PCB with the TIA, ADC, MCU, and power on one board.

Out of scope for Rev A: incubator control, automated liquid handling, wireless cloud dashboard, clinical/field regulatory certification.

---

## 2. Constraints

1. **Budget:** student project; PCB fabrication via Hack Club; components should be low-cost and hand-solderable.
2. **No breadboard:** prototype using a modular carrier PCB and breakout modules instead of a solderless breadboard.
3. **Hand assembly:** prefer 0805/1206 passives, SOIC/SOT-23 or module headers; avoid BGA/QFN if possible.
4. **Low voltage:** USB 5 V or 3.3 V/battery; no mains voltage; no electrical contact with liquid.
5. **Sample:** 1.5 mL tube or cuvette; 100–1000 µL; milk and buffer; sealed and wipeable.
6. **Optics:** 470 nm blue excitation; green GFP emission (~509 nm); must block blue excitation from the detector.
7. **Dark environment:** ambient room light must not dominate the signal.
8. **Fixed geometry:** repeatable sample/LED/filter/detector positions.
9. **Documentation:** time-lapse for Hack Club; KiCad/EasyEDA files, BOM, firmware, test report released openly.
10. **Safety:** BSL-1 biological work only with mentor approval; electronics low voltage; sealed sample chamber.

---

## 3. Requirements

### Optical requirements

| ID | Requirement | Verification |
| --- | --- | --- |
| OPT-1 | Excitation centered at 470 nm ± 20 nm | LED datasheet/spectrum; measure with filter if available |
| OPT-2 | Excitation filter passes ~470 nm band | Compare blank/water with and without filter |
| OPT-3 | Emission filter passes green (~510–530 nm band or >500 nm long-pass) and blocks blue LED | Blank/water with LED on must be near dark noise |
| OPT-4 | Optical path fixed and repeatable | Repeated readings of same sample; CV target < 5% after warm-up |
| OPT-5 | Sample chamber light-tight | Room lights on vs off with blank; difference within noise |
| OPT-6 | Sample volume 100–1000 µL, sealed, no electrical contact | Visual/mechanical check; leak test with water |
| OPT-7 | Geometry: 90 degree excitation/detection preferred; 180 degree allowed only with strong emission filter/baffles | Compare blank background and signal |

### Electrical requirements

| ID | Requirement | Verification |
| --- | --- | --- |
| ELEC-1 | Constant-current LED driver, adjustable 5–20 mA, stable within ±2% after warm-up | Measure LED current; log reference photodiode |
| ELEC-2 | Reference photodiode measures LED output | Compare reference channel over time/temperature |
| ELEC-3 | Sample photodiode + transimpedance amplifier with selectable gain (at least 2 ranges) | Test with known standard; check saturation |
| ELEC-4 | ADC at least 16-bit; sample, reference, temperature channels | Read noise floor; check resolution |
| ELEC-5 | Temperature sensor near sample/LED, ±0.5 C or better | Compare with reference thermometer |
| ELEC-6 | MCU controls LED, reads ADC, averages, stores calibration, logs CSV | Firmware test with known inputs |
| ELEC-7 | Power: USB 5 V or battery; analog supply filtered | Measure rail noise; check brownout |
| ELEC-8 | Test points for LED current, TIA output, reference, ADC input, ground | Visual/probe check |

### Mechanical requirements

| ID | Requirement | Verification |
| --- | --- | --- |
| MECH-1 | Dark box with removable light-tight lid; optional lid interlock | Visual/light-leak test |
| MECH-2 | Filter mounts for 25 mm or 12.5 mm filters (choose one standard) | Fit check |
| MECH-3 | Sample holder accepts 1.5 mL tube or cuvette; fixed height/rotation | Repeatability test |
| MECH-4 | 3D-printable or cardboard prototype; mounting holes for PCB | Fit check |
| MECH-5 | No electrical path to liquid; wipeable surfaces | Visual check |

### Firmware/data requirements

| ID | Requirement | Verification |
| --- | --- | --- |
| FW-1 | Dark reading (LED off), blank reading, sample reading | Compare with manual measurement |
| FW-2 | Fixed LED warm-up and integration time; average N readings | Repeated blank test |
| FW-3 | Compute sample/reference ratio and blank-subtracted signal | Compare with spreadsheet calculation |
| FW-4 | Store calibration curve; export raw counts + metadata as CSV | Open CSV; inspect fields |
| FW-5 | Log timestamp, temperature, LED current/reference, sample channel | Inspect log |
| FW-6 | Display/status or USB serial output | Manual test |

### Safety/cost/manufacturing requirements

| ID | Requirement | Verification |
| --- | --- | --- |
| SAF-1 | Low voltage only; no mains; sealed sample | Design review |
| SAF-2 | No electrical contact with milk; disposable sample vessel | Design review |
| SAF-3 | BSL-1 biological work only with mentor approval | Safety review |
| COST-1 | Rev A electronics BOM target < $150 excluding PCB fab/3D printing (stretch) | BOM review |
| MFG-1 | 2-layer PCB preferred; hand-solderable; headers for modules | Design review |
| MFG-2 | Silkscreen labels, polarity marks, mounting holes, test points | Visual review |
| DOC-1 | KiCad/EasyEDA files, BOM, firmware, test report, time-lapse | Repository check |

---

## 4. System architecture

Signal chain:

USB/battery -> power regulation -> MCU -> LED driver -> 470 nm LED -> excitation filter -> sample -> emission filter -> photodiode -> transimpedance amplifier -> ADC -> MCU -> display/SD/USB

Reference path:

LED -> reference photodiode -> ADC -> MCU

Auxiliary:

Temperature sensor -> MCU

---

## 5. Interfaces

### Optical/mechanical

- LED and sample at 90 degrees if possible; photodiode on the third axis.
- Excitation filter between LED and sample; emission filter between sample and photodiode.
- Baffles between LED and detector to block direct light.
- Sample holder centered; fixed distance to filter/detector.
- Standardize on one filter diameter (25 mm is common; 12.5 mm is smaller/cheaper).

### Electrical

- MCU board header: power, ground, LED enable/PWM, ADC SPI/I2C, reference, temperature, display/SD.
- LED driver: separate input power, enable, current set; test point for LED current.
- TIA output: 0–3.3 V (or ADC input range); test point; optional RC filter.
- Reference photodiode: TIA or resistor load to ADC; test point.
- Keep analog ground/return short and separate from LED current loop.

### Data

CSV fields: timestamp, mode (dark/blank/sample), sample_id, LED_current_mA, reference_counts, sample_counts, ratio, temperature_C, integration_ms, averages.

---

## 6. Trade studies

### Modular vs integrated

- **Rev A modular:** lower risk, easy to swap modules, hand-solder headers, cheaper first fab. Recommended.
- **Rev B integrated:** smaller/cleaner, better analog layout, but harder to debug. Do after Rev A works.

### 90 degree vs 180 degree optics

- **90 degree:** much lower direct blue background; better for fluorescence; slightly larger mechanical assembly. Recommended if possible.
- **180 degree:** compact; relies heavily on emission filter/baffles; risk of blue bleed-through.

### Detector

- **Photodiode + TIA:** simple, linear, easy to characterize; recommended.
- **Color sensor/camera:** easier integration but harder to calibrate/control; optional later.
- **Photoresistor:** avoid; slow, nonlinear, temperature-sensitive.

### ADC/MCU

- **RP2040/ESP32/STM32 + 16-bit ADC breakout:** easy, inexpensive, well-supported.
- **Integrated MCU ADC:** okay for Rev B if resolution/noise sufficient; 16-bit external ADC preferred for Rev A.

### Filters

- **Proper bandpass/long-pass filters:** needed for quantitative work; buy/borrow characterized filters.
- **Colored acrylic:** okay for a quick demo; not ideal for publication without characterization.

---

## 7. Mechanical design notes

- Dark box: matte black inside; overlapping lid lip; light-tight tape/foam; cable glands/light traps.
- Sample holder: 1.5 mL tube or 10 mm cuvette; fixed stop; removable for cleaning; sealed with cap/lid.
- Filter mounts: slots with retaining ring/tape; label excitation vs emission; prevent swapping.
- LED: heatsink if current high; diffuser optional; keep LED driver away from TIA.
- Photodiode: shielded from direct LED; aperture/baffle; short leads to TIA.
- 3D printing: PLA/PETG black; avoid translucent; test light leaks.

---

## 8. PCB layout rules

- 2-layer minimum; 4-layer if budget allows (ground plane helps analog).
- Keep TIA input trace short; guard/clean around photodiode input; avoid flux residue.
- Separate LED driver current loop from TIA/ADC analog area; star ground or ground plane.
- Filter power rails; place decoupling near ICs.
- Test points: LED current, TIA out, reference, ADC in, 3V3, 5V, GND.
- Connectors keyed/labeled; polarity marks; mounting holes.
- ESD protection on external connectors; strain relief.
- Silkscreen: board name, revision, date, pin labels, warning “low voltage / keep dry.”
- Design for hand soldering: 0805/1206 passives, SOIC/SOT-23, headers.

---

## 9. Firmware state machine

1. **Boot:** initialize ADC, display, SD; load calibration from flash/SD if available.
2. **Warm-up:** LED on at set current for N minutes; monitor reference photodiode.
3. **Dark:** LED off; average N ADC samples; store dark offset.
4. **Blank:** LED on; sample blank; average N; compute blank-subtracted/ratio.
5. **Sample:** LED on; average N; compute signal; display/log.
6. **Calibration mode:** enter known standard concentrations; fit line; store coefficients.
7. **Export:** CSV over USB/SD.

Fail-safes: detect saturation (ADC near full scale), LED current out of range, reference too low, temperature out of range; warn user.

---

## 10. Verification and validation plan

1. **Bring-up:** check rails, LED current, TIA output with LED blocked/open; no smoke.
2. **Dark noise:** LED off, blank chamber; mean/SD.
3. **Light leak:** room light on/off with blank; must be within noise.
4. **Optical blank:** water/buffer with LED on; compare with dark; emission filter must block blue.
5. **Standard curve:** fluorescein or GFP dilution series; compare with plate reader; slope, R², LOD, dynamic range.
6. **Repeatability:** same standard 10 times; CV; power-cycle drift.
7. **Temperature:** log drift over 30–60 min warm-up.
8. **Milk:** blank milk, milk + standard, milk + cells + drug; compare with buffer.
9. **Plate-reader comparison:** same samples both instruments; correlation/Bland-Altman.
10. **Documentation:** record time-lapse, test report, BOM, firmware version.

---

## 11. Risks and mitigations

| Risk | Mitigation |
| --- | --- |
| Blue light leaks to detector | 90 degree geometry, baffles, proper emission filter, blank test |
| Too weak signal | Larger photodiode, lower-noise TIA, longer integration, more cells, higher gain range |
| Saturation | Selectable TIA gain, neutral density/dilution, shorter integration |
| LED drift | Constant-current driver, reference photodiode, warm-up |
| Ambient light | Light-tight box, lid lip, cable light traps |
| Milk scattering | Dilution/filtration, blank subtraction, 90 degree geometry |
| Analog noise | Short TIA input, ground plane, shielding, clean supply |
| Scope creep | Rev A modular carrier only; integrate later |
| Budget | Hack Club PCB fab; school modules; buy filters/essential parts only |

---

## 12. Milestones

1. **M0:** requirements review (this document) + block diagram.
2. **M1:** schematic + BOM + mechanical sketch; review with teacher/mentor.
3. **M2:** order Rev A modular carrier PCB via Hack Club (time-lapse).
4. **M3:** assemble; bring-up; dark/blank tests.
5. **M4:** standard curve with fluorescein/GFP; repeatability.
6. **M5:** compare with plate reader; milk tests.
7. **M6:** Rev B integrated PCB if needed; write test report/paper.

---

## 13. Deliverables

- KiCad/EasyEDA schematic, PCB, Gerbers
- BOM with prices/vendors
- Firmware source + CSV format
- Mechanical files (STL/STEP) or cardboard template
- Test report with dark noise, standard curve, repeatability, milk, plate-reader comparison
- Time-lapse/build log
- Open-source license and README

---

## 14. Open questions

- Which filter wavelengths/diameters can we get cheaply/borrow?
- Which sample vessel: 1.5 mL tube vs cuvette?
- What is the expected GFP signal range in our cells/milk?
- Do we have plate-reader access for comparison?
- Can Hack Club cover only PCB fab or also components?
- Which MCU/ADC modules does the school already have?
