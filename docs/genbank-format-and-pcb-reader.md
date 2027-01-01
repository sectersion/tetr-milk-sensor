# GenBank Format, GenScript, and Custom PCB Reader Requirements

## 1. GenScript vs GenBank

**GenScript** is a gene-synthesis/cloning company, not a file format. **GenBank** (`.gb` / `.gbk`) is the standard plain-text DNA file format that tools and vendors use to describe a plasmid: the sequence plus annotations (features such as promoter, gene, terminator, origin, resistance marker).

When you order from GenScript, Twist, or IDT, you normally upload a **GenBank** or **FASTA** file (or use their online plasmid tool). GenBank is better for a plasmid because it carries the feature annotations; FASTA is just the raw sequence.

| Format | Extension | Contains | Use it for |
| --- | --- | --- | --- |
| **GenBank** | `.gb`, `.gbk` | Sequence + feature annotations | Plasmid maps, sharing with mentor, ordering cloned DNA |
| **FASTA** | `.fa`, `.fasta`, `.fna` | Sequence only | Gene fragments, primers, simple sequence exchange |
| **SnapGene** | `.dna` | SnapGene project file | Opening in SnapGene/Benchling; export GenBank before sending to a vendor |

### What a GenBank file looks like

A real plasmid file is thousands of bases and has many features. The structure looks like this (tiny illustrative example, not a real plasmid):

```text
LOCUS       example_plasmid        12 bp    DNA     circular SYN 01-JAN-2027
DEFINITION  Example plasmid map.
ACCESSION   example
VERSION     example.1
FEATURES             Location/Qualifiers
     source          1..12
                     /organism="synthetic DNA construct"
     misc_feature    1..6
                     /label=promoter
     CDS             7..12
                     /label=GFP
ORIGIN
        1 atgcgt acgta a
//
```

The important parts:

- `LOCUS` / `DEFINITION` — name and description.
- `FEATURES` — the annotation table. Locations are 1-based and can be `1..100`, `complement(1..100)` for reverse strand, or `join(...)` for joined features.
- `ORIGIN` — the DNA sequence, usually with line numbers and spaces.
- `//` — end of record.

Benchling, SnapGene, and Addgene can all import/export GenBank. If you open a `.gb` file in a text editor, you can read the features and sequence directly.

### GenScript ordering workflow

1. Export your construct as **GenBank** from Benchling/SnapGene (or upload FASTA for a simple gene fragment).
2. Choose the service: gene fragment, cloned gene, or full plasmid. Specify the backbone/vector, insert, restriction sites or Gibson overlaps, tags, and whether you want codon optimization.
3. Get a quote. GenScript (and similar vendors) often require an institutional account/purchase order; a high-school student should order through a mentor/lab, not a personal account.
4. The vendor synthesizes the DNA, clones it, sequence-verifies it, and ships plasmid DNA or a fragment.
5. When it arrives: check the sequence/map, transform *E. coli* K-12, select, and verify again.

---

## 2. What a custom PCB fluorescence reader actually needs

The minimal idea is right: **blue light emitter + green-sensitive receiver**. But “LED + photodiode” alone is not a usable fluorescence reader. The hard part is separating weak green GFP emission from the much brighter blue excitation light and from ambient light, then measuring it reproducibly.

### Minimum viable optical/electronic chain

```mermaid
flowchart LR
  MCU[Microcontroller] --> LEDDriver[Constant-current LED driver]
  LEDDriver --> LED[470 nm blue LED]
  LED --> ExcFilter[Excitation filter]
  ExcFilter --> Sample[Sealed sample chamber]
  Sample --> EmFilter[Green emission filter]
  EmFilter --> PD[Photodiode]
  PD --> TIA[Transimpedance amplifier]
  TIA --> ADC[ADC]
  ADC --> MCU
  LED --> RefPD[Reference photodiode]
  RefPD --> ADC
  Temp[Temperature sensor] --> MCU
  MCU --> Output[Display / USB / SD / WiFi]
```

### Functional requirements

1. **Excitation:** 470 nm blue LED (GFP absorbs around 470–490 nm), driven by a **constant-current driver** — not just a resistor — so brightness does not drift with battery voltage or temperature. A **reference photodiode** near the LED measures its output so the firmware can normalize each reading.
2. **Excitation filter:** a blue bandpass filter (e.g., ~470 nm) to clean up the LED spectrum and reduce unwanted wavelengths.
3. **Sample chamber:** light-tight, fixed geometry, sealed, and wipeable; holds a disposable cuvette or 1.5 mL tube. The sample must never touch electronics. Keep the optical path fixed so every tube has the same geometry.
4. **Emission filter:** a green bandpass (~510–530 nm) or long-pass (>500 nm) filter in front of the detector. This is essential: it blocks the blue excitation light and lets only GFP’s green emission through. Without it, the detector mostly sees blue light.
5. **Detector:** a silicon **photodiode** (good green sensitivity) followed by a **transimpedance amplifier** (converts tiny photocurrent to voltage) and an ADC. A color sensor or camera module can work too, but a photodiode + TIA is simpler to characterize and calibrate.
6. **ADC + microcontroller:** 16-bit ADC or better if possible; RP2040/ESP32/STM32-class MCU; fixed integration time and averaging; store calibration and raw data.
7. **Dark enclosure and baffles:** block room light; keep the LED and detector at 90° if possible (reduces direct blue light hitting the detector), or use a good emission filter and baffles in a 180° layout. A light-tight lid with a latch helps reproducibility.
8. **Temperature:** a temperature sensor near the sample/LED; fluorescence and LED output change with temperature. At minimum, log temperature; ideally let the sample equilibrate.
9. **Power and output:** USB or battery; display, SD card, USB serial, or WiFi logging. Include a dark-frame (LED off) reading and a blank reading in every session.
10. **Calibration/software:** compute blank-subtracted signal, ratio to reference photodiode, standard curve, LOD (blank + 3 SD), and repeatability. Log raw counts, not just final numbers.

### What “just blue LED + green receiver” misses

- **Excitation bleed-through:** the blue LED is far brighter than GFP emission; without a green emission filter, the receiver sees the LED, not GFP.
- **Drift:** LED brightness and detector gain change with temperature, battery voltage, and time; a reference channel helps.
- **Ambient light:** even small leaks swamp a weak fluorescence signal; the chamber must be genuinely light-tight.
- **Milk scattering/autofluorescence:** milk fats/proteins scatter light and glow; use blank milk, dilution/filtration, and fixed geometry. A 90° detection angle can reduce scattered excitation light.
- **Saturation and noise:** choose gain/integration time so the brightest sample does not saturate; average multiple readings; characterize noise with blanks.

### Validation plan for the reader

1. **Dark noise:** LED off, measure blank chamber; report mean and SD.
2. **Blank/background:** buffer and milk without GFP; check light leaks and autofluorescence.
3. **Standard curve:** fluorescein or purified GFP dilution series; compare with a plate reader; report slope, R², LOD, dynamic range.
4. **Repeatability/drift:** measure the same sample repeatedly over time and across power cycles; report coefficient of variation.
5. **Milk matrix:** spike known doxycycline into buffer and milk; run the TetR-GFP assay; compare LOD and recovery.
6. **Plate-reader comparison:** same samples on both instruments; Bland–Altman or correlation plot.

### Is the PCB itself publishable?

Yes — as an **open-source hardware/instrumentation contribution** if you document the design, bill of materials, optical characterization, calibration, and validation against a plate reader and real milk samples. Combined with the TetR-GFP assay, it is a stronger story than “phone camera sees green.” But the claim still needs real data, controls, and honest limitations.

---

## 3. What to do right now

1. **Do not order DNA or fabricate a PCB yet.** First get mentor/teacher approval and define the experiment.
2. **Open a free Benchling account** (or install SnapGene Viewer) and find an existing TetR/tetO-GFP plasmid on Addgene. Import its GenBank file; inspect the features; export a GenBank file and open it in a text editor to see the format.
3. **If no suitable plasmid exists**, draft the circuit in Benchling, annotate the parts (backbone, origin, resistance, TetR, promoter, tetO, GFP, terminator), and export GenBank for your mentor to review.
4. **Ask your teacher/mentor** about BSL-1 lab access, competent *E. coli* K-12, plate reader access, and how the school/lab orders DNA. Ask whether they already have a TetR-GFP plasmid or can request one from Addgene.
5. **For the PCB:** draw the block diagram above and build a breadboard prototype first — 470 nm LED + driver, emission filter, photodiode + TIA/ADC, dark box — and test with a fluorescein/GFP standard or a green LED. Characterize the optics before spinning a board.
6. **When the optics work**, design the PCB with the reference photodiode, sealed sample chamber, MCU, and logging; then validate against a plate reader and milk.
