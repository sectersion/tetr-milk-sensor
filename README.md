# tetr-milk-sensor

A low-cost **TetR-GFP bacterial sensor** for tetracycline/doxycycline residues in milk, plus a phone-readout model and simulator.

**Status:** Stage 0 — proposal, plasmid design, and computational MVP. No wet-lab data yet.

## Core question

Can a low-cost, phone-readable GFP readout detect tetracycline or doxycycline from a TetR-based *E. coli* K-12 sensor in milk — and how does it compare with a standard plate reader?

## Quick start

Requires Go 1.22+ and GNU Make.

```bash
make sensor
bin/tetr-sensor --matrix 1:10 --hours 4 --replicates 20
bin/tetr-sensor --csv --matrix 1:10 --max 1000 > curve.csv
make test
```

Open [viz/sensor-sim.html](viz/sensor-sim.html) in a browser for the interactive simulator (sliders for drug, milk dilution, time, and design knobs: TetR strength, GFP promoter strength, copy number, GFP half-life, plus presets like low-copy SC101 and ssrA GFP).

The model includes:

- TetR/tetO promoter activation by doxycycline/tetracycline
- High-dose translation inhibition (the same drug can inhibit the ribosome, so the response can be bell-shaped)
- GFP production and decay over time
- Milk background, scattering, drug binding, and extra noise
- Phone green-channel gain, offset, noise, and saturation
- Estimated limit of detection (blank + 3 SD) for buffer, 1:10 milk, 1:4 milk, and whole milk

**The parameters are illustrative starting guesses, not fitted lab measurements.** Fit them to real plate-reader and phone data before trusting the numbers.

## Visualizations

Interactive 3D artifacts (work offline in a browser; drag to rotate, scroll to zoom):

- [3D plasmid viewer](viz/plasmid-3d.html) — the 4,077-bp pJKR-H-tetR plasmid with a stylized DNA double helix and real annotated parts; click a part or legend item to inspect it.
- [3D protein viewer](viz/protein-viewer.html) — real PDB structures of TetR (2TRT, dimer with tetracycline) and sfGFP (2B3P, chromophore highlighted).

Static previews:

![3D plasmid model](docs/plasmid-3d.png)

![TetR dimer with tetracycline](docs/tetr-structure.png)

![sfGFP with chromophore](docs/sfgfp-structure.png)

Structure credits: TetR PDB [2TRT](https://www.rcsb.org/structure/2TRT) (Hinrichs et al., 1994); sfGFP PDB [2B3P](https://www.rcsb.org/structure/2B3P) (Pedelacq et al., 2006).

## Hardware

Rev 1 hardware design (`hardware/rev1/`) is based on [project-piCo](https://github.com/sabogalc/project-piCo) by [sabogalc](https://github.com/sabogalc). Credit to the original design; the upstream project notes its files are freely available, and we are crediting it explicitly here.

## Project documents

- [docs/food-safety-mvp.md](docs/food-safety-mvp.md) — question, circuit design, model, experiment plan, safety, glossary
- [docs/phone-reader-mvp.md](docs/phone-reader-mvp.md) — low-cost phone fluorescence reader design, experimental plan, references
- [docs/plasmid-design-tools.md](docs/plasmid-design-tools.md) — software and workflow for designing the plasmid
- [docs/dna-fabrication-and-transformation.md](docs/dna-fabrication-and-transformation.md) — DNA fabrication costs, transformation protocol, and verification
- [docs/genbank-format-and-pcb-reader.md](docs/genbank-format-and-pcb-reader.md) — GenBank format, GenScript ordering, and custom PCB reader requirements
- [docs/pjkr-h-tetr-analysis.md](docs/pjkr-h-tetr-analysis.md) — analysis of Addgene #62561 (pJKR-H-tetR) and the Rogers et al. 2015 paper
- [docs/rogers-2015-plain-english.md](docs/rogers-2015-plain-english.md) — plain-language walkthrough of the paper and Tet-Off circuit
- [docs/next-steps-after-62561.md](docs/next-steps-after-62561.md) — concrete lab and hardware plan after finding #62561
- [docs/spore-biosensors-and-future-ideas.md](docs/spore-biosensors-and-future-ideas.md) — spores, stable sensors, and long-term biosensor ideas
- [docs/project-summary-and-abstract.md](docs/project-summary-and-abstract.md) — working title, proposal, abstract templates, and mentor email
- [docs/pcb-reader-design-brief.md](docs/pcb-reader-design-brief.md) — modular PCB fluorometer requirements and validation plan
- [docs/pcb-reader-engineering-design.md](docs/pcb-reader-engineering-design.md) — formal engineering design document with constraints, requirements, and verification
- [docs/biology-bill-of-materials.md](docs/biology-bill-of-materials.md) — biology BOM, what to borrow, what to order, budget tiers
- [docs/funding-for-student-project.md](docs/funding-for-student-project.md) — funding strategy for a student project
- [docs/learning-path-plasmid-biosensor-design.md](docs/learning-path-plasmid-biosensor-design.md) — how to learn plasmid and biosensor design
- [docs/research-roadmap.md](docs/research-roadmap.md) — how academic research works, publication paths, mentor email template, checklist
- [docs/circuit-card.md](docs/circuit-card.md) — one-page plain-English circuit card
- [docs/tetr-switch.svg](docs/tetr-switch.svg) — OFF/ON TetR switch diagram
- [docs/phone-reader.svg](docs/phone-reader.svg) — phone reader optical path diagram

## What you are designing

You are **not** designing the TetR protein. TetR is a natural repressor from *E. coli*, and tetO is its natural DNA operator. You are designing the **DNA circuit/plasmid**: which existing parts go together and in what order (TetR gene, tetO + GFP promoter, GFP gene, backbone, selection marker).

## Safety

- *E. coli* K-12 only, BSL-1, with teacher/mentor approval.
- No clinical samples, pathogens, toxins, or self-experimentation.
- Grocery-store milk only; handle doxycycline/tetracycline standards as chemicals.
- Get written approval before any wet-lab work.

## Layout

```text
sensor.go              model + CLI
sensor_test.go         tests
main.go                CLI entry point and flag helpers
viz/sensor-sim.html    interactive browser simulator
viz/plasmid-3d.html    3D plasmid viewer
viz/protein-viewer.html 3D TetR/sfGFP viewer
viz/vendor/            local Three.js and 3Dmol.js
viz/data/              local PDB structures
viz/                   interactive visualizations
docs/                  proposal, roadmap, phone-reader plan, diagrams
```
