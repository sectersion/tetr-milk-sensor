# PCB Fluorometer Design Brief

**Goal:** design a low-cost, open-source PCB fluorometer for a TetR-GFP *E. coli* biosensor in buffer and milk, and validate it against a plate reader.

**Important:** you do not need a breadboard to start designing, but do not fabricate the final integrated analog board before testing the optics/electronics. A good middle path is a **modular carrier PCB** that plugs into off-the-shelf breakout boards; test it, then integrate.

---

## 1. Design principles

1. **Modular first, integrated later.** Design a carrier board with headers for an MCU dev board, ADC breakout, photodiode/TIA module, LED driver, and sensors. Once the optics and firmware work, integrate the analog front-end onto one PCB.
2. **Fixed geometry.** The sample tube/cuvette, LED, filters, and detector must be held in the same position every time.
3. **Sealed sample chamber.** Milk never touches electronics; use a disposable tube/cuvette and a wipeable, light-tight holder.
4. **Block the blue light.** The emission filter is not optional. GFP emission is weak compared with the blue excitation LED.
5. **Normalize drift.** Use a reference photodiode to measure LED brightness and divide the sample signal by it.
6. **Characterize before trusting.** Standard curves, blanks, dark noise, repeatability, and plate-reader comparison come before biological claims.

---

## 2. Optical path

- **Excitation:** 470 nm blue LED → excitation filter (~470 nm bandpass) → sample.
- **Sample:** GFP absorbs blue light and emits green light (~509 nm).
- **Emission:** green bandpass (~510–530 nm) or long-pass (>500 nm) filter → photodiode.
- **Geometry:** 90 degrees between excitation and detection reduces direct blue light; 180 degrees is smaller but needs a very good emission filter and baffles. Start with 90 degrees if the mechanical design allows.
- **Reference:** a second photodiode near the LED (with a neutral diffuser/attenuator) measures LED output for normalization.

---

## 3. Electronic blocks

1. **LED driver:** constant-current driver for the 470 nm LED; enable/PWM control from the MCU; measure LED current or reference photodiode.
2. **Photodiode + TIA:** silicon photodiode with good green sensitivity; transimpedance amplifier converts photocurrent to voltage; choose feedback resistor/capacitor for expected signal and bandwidth.
3. **ADC:** 16-bit or better; differential input if possible; measure sample channel, reference channel, temperature, and optional dark channel.
4. **MCU:** RP2040, ESP32, or STM32-class; control LED, read ADC, average, store calibration, log to USB/SD/display/WiFi.
5. **Temperature sensor:** near sample/LED; log temperature; optionally compensate.
6. **User interface:** OLED/LCD, buttons, USB serial, SD card, or WiFi; at minimum, USB logging and a status LED.
7. **Power:** USB or battery; low-noise regulator for analog supply; separate analog/digital ground care.
8. **Protection:** low voltage only; no electrical contact with liquid; ESD protection; sealed enclosure.

---

## 4. Suggested off-the-shelf modules for prototype

You do not need exact part numbers yet; these categories are enough to design the carrier board:

- MCU dev board (RP2040/Pico, ESP32, or STM32 Nucleo)
- 16-bit ADC breakout (e.g., ADS1115/ADS1118 class)
- Photodiode + transimpedance amplifier module, or a photodiode and an op-amp breakout
- 470 nm LED + constant-current driver module (or LED + driver circuit on the carrier)
- Green emission filter and blue excitation filter
- Temperature sensor (TMP117/DS18B20 class)
- OLED display / SD card breakout / USB
- Battery or USB power

**Carrier PCB:** headers for the modules, LED driver circuit, reference photodiode, sample/filter mounts, and test points. Once validated, make an integrated board.

---

## 5. Design tools

- **KiCad** (free, open-source): schematic + PCB layout; good for publication/open-source hardware.
- **EasyEDA** (browser-based): easy prototyping and JLCPCB integration.
- **LTspice/SPICE:** simulate the TIA and LED driver before ordering.
- **FreeCAD/OpenSCAD:** design the dark box/sample holder and export STL for 3D printing.

---

## 6. Firmware/software requirements

- LED warm-up and fixed integration time.
- Dark reading (LED off), blank reading, sample reading.
- Average N readings; report mean and SD.
- Reference-channel normalization.
- Store calibration curve and raw counts.
- Log timestamp, temperature, LED current/reference, sample channel.
- Export CSV over USB/SD.
- Safety: no sample detection if lid open? Optional interlock.

---

## 7. Validation plan

1. **Dark noise:** LED off, blank chamber; mean and SD.
2. **Light leak:** room lights on vs off with blank; must be negligible.
3. **Standard curve:** fluorescein or purified GFP dilution series; compare with plate reader; slope, R², LOD, dynamic range.
4. **Repeatability/drift:** same sample repeated over time and across power cycles; coefficient of variation.
5. **Temperature:** measure blank/standard at different temperatures; log drift.
6. **Milk:** blank milk, milk + GFP standard, milk + cells + drug; compare with buffer.
7. **Plate-reader comparison:** same samples on both instruments; correlation/Bland-Altman.

---

## 8. Design review checklist

- [ ] Emission filter blocks blue LED sufficiently (test with blank/water).
- [ ] Sample chamber is light-tight and sealed.
- [ ] LED current is stable and within LED rating.
- [ ] TIA gain does not saturate for the brightest sample.
- [ ] ADC range matches TIA output.
- [ ] Reference photodiode works and normalization improves drift.
- [ ] Dark current/offset is measured and subtracted.
- [ ] Geometry is fixed and repeatable.
- [ ] Temperature is logged.
- [ ] Calibration can be stored and exported.
- [ ] BOM and schematic are documented for open-source release.
- [ ] No electrical path to liquid; low voltage only.

---

## 9. Rough budget

- Prototype boards (5): roughly $5–$50 depending on size/vendor.
- Modules/components/filters/enclosure: roughly $50–$200+ depending on what you already have.
- 3D-printed holder/dark box: school makerspace or local library if available.
- Get quotes; don't order the final integrated board before testing the modular version.

---

## 10. What to do right now (no breadboard needed)

1. Create a KiCad or EasyEDA project.
2. Draw the block diagram and schematic for the **modular carrier board**.
3. Choose the sample holder/filter geometry; make a mechanical sketch with dimensions.
4. Simulate the TIA and LED driver.
5. Build a BOM with prices and check what the school/mentor already has.
6. Ask your teacher/mentor to review the schematic before ordering boards.
7. Order only the modular carrier board/prototype if approved; test with a green LED/fluorescein standard first.

---

## 11. Risks

- **Optical background:** blue light leaking past the filter; fix with better filter/baffles/90-degree geometry.
- **Sensitivity:** photodiode/TIA noise too high for weak GFP; try larger photodiode, lower-noise op-amp, longer integration, or more cells/signal.
- **Milk scattering:** turbidity reduces signal; dilution/filtration and blank subtraction.
- **Drift:** LED/temperature; reference channel and warm-up.
- **Scope creep:** do not integrate everything on the first board; prove the optical chain first.
