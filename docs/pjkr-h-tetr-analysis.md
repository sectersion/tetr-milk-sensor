# pJKR-H-tetR (Addgene #62561) Analysis

Reference files are in `references/` (kept local and git-ignored):

- `references/pJKR-H-tetR-addgene-62561.gbk` — full GenBank sequence (4077 bp)
- `references/pJKR-H-tetR-map.png` — SnapGene map from Addgene
- `references/rogers-2015-gkv616.pdf` — Rogers et al., Nucleic Acids Research 2015

---

## What this plasmid is

**pJKR-H-tetR** is a complete, single-plasmid bacterial tetracycline biosensor from the George Church lab (Rogers et al. 2015, *Nucleic Acids Res.*, PMID 26152303). It encodes both TetR and a TetR-repressed superfolder GFP reporter.

- **Backbone:** pUC, high copy (~100–500 copies per cell per the paper)
- **Origin:** ColE1/pMB1/pBR322/pUC (GBK: `rep_origin 1090..1678`)
- **Selection:** AmpR / beta-lactamase (GBK: `CDS 59..919`); paper used carbenicillin
- **Host in paper:** *E. coli* DH5
- **Size:** 4077 bp
- **Addgene price:** $94 academic/nonprofit (plus shipping; UBMTA terms)

## Feature map from the GenBank file

| Feature | Coordinates | Notes |
| --- | --- | --- |
| AmpR (beta-lactamase) | 59..919 | Ampicillin/carbenicillin resistance |
| ori | 1090..1678 | High-copy ColE1/pUC origin |
| rrnB T1 terminator | 1937..2023 | Terminator before the GFP cassette |
| tet operator 1 | 2185..2203 | TetR binding site, overlaps PLtetO-1 |
| PLtetO-1 promoter | 2185..2258 | Modified lambda PL promoter with two tet operators (Lutz and Bujard 1997) |
| tet operator 2 | 2210..2228 | Second TetR binding site |
| superfolder GFP | 2297..3010 | Bright, robust GFP reporter |
| Shine-Dalgarno / RBS | 3303..3311 | RBS upstream of TetR |
| TetR | 3319..3942 | Tetracycline repressor protein |
| T7 terminator | 3996..4043 | Terminator after TetR |

## Important annotation gap: the TetR promoter

The Addgene/SnapGene GenBank file does **not** annotate a promoter upstream of TetR. The paper methods fill this in:

> “GFP was followed by a transcriptional terminator prefixing the **proB promoter** and strong RBS `gaaataaggaggtaatacaa`, which facilitated expression of the transcriptional regulator.”

So TetR is driven by the **medium-strength constitutive proB promoter** plus a strong RBS. That sequence is in the GBK upstream of the TetR CDS (around the 3100–3318 region), but it is unannotated. This is exactly the kind of thing to check in the sequence/paper, not just the Addgene feature table.

For the GFP cassette, the paper says the standard induction plasmids use the **strong g10 RBS** driving sfGFP, with the rrnB T1 terminator before the inducible promoter.

---

## What the paper measured

### Design

- Single plasmid encoding both the regulator and the fluorescent reporter.
- High-copy pJKR-H plasmids: pUC origin + beta-lactamase (AmpR).
- Low-copy pJKR-L plasmids: same design but with the SC101 origin (~25 copies).
- Host: DH5, maintained with carbenicillin.
- Inducer used for TetR characterization: **anhydrotetracycline (aTc)**, not tetracycline or doxycycline.

### Assay protocol used in the paper

1. Grow overnight to saturation; dilute 1:100 into fresh LB.
2. Grow 4 h at 37 °C, 200 rpm.
3. Transfer 150 µL log-phase cells to a 96-well plate; add inducer in triplicate.
4. Plate reader: excitation 485/20 nm, emission 528/20 nm, 37 °C, fast shaking; measure fluorescence and OD600 every 10 min for 15 h.
5. Normalize fluorescence to cell density (AFU/OD600).
6. Use pUC19-transformed cells (no GFP reporter) as the autofluorescence/background control.

### Key results for TetR

- The high-copy TetR biosensor had lower uninduced GFP than some other sensors (e.g., TtgR), and in the low-copy configuration its uninduced fluorescence was within background.
- The paper reports a high fold-induction for high-copy sensors (Table 1), but the high-copy TetR sensor showed a **broad single-cell fluorescence distribution when partially induced** — relevant if you care about single-cell uniformity vs bulk/phone/plate-reader averages.
- High-copy biosensors began producing fluorescence above background within ~30 min and reached maximum within ~5 h at the highest induction; low-copy sensors took ~50 min to start and could require >8 h to reach maximum.
- Repressor-based sensors stopped accumulating fluorescence at stationary phase.
- The paper fits dose-response to a Hill function; TetR half-maximal aTc was in the tens-of-nM range (Table 1 lists ~81 nM high-copy and ~54 nM low-copy; check Table 1 in the PDF for exact fits).

---

## What this means for the milk sensor project

**Good news:** #62561 is already a complete one-plasmid TetR/tetO-GFP bacterial circuit, with a medium-strength constitutive TetR promoter and a strong RBS. You do not need to build TetR + reporter from scratch for the baseline.

**Caveats to test:**

1. The paper characterized **aTc**, not doxycycline or tetracycline. aTc is a strong, non-antibiotic TetR inducer and a good positive control; doxycycline/tetracycline potency and ribosome inhibition at high doses will differ. You need your own dose-response in your assay conditions.
2. High copy (pUC) gives strong signal but can mean more leak and more cell-to-cell variability. The paper saw broad single-cell distribution for TetR at partial induction. If leak is a problem, the low-copy SC101 version is a natural variant to test.
3. Ampicillin/carbenicillin selection is fine for the sensor (it is not tetracycline), but ampicillin degrades over time — use fresh plates and check growth.
4. Milk matrix (scattering, autofluorescence, drug binding) and phone/PCB readout are still your contributions; the paper did not test milk or a phone reader.

## First design variants to consider

Once you have the baseline working, your first “own DNA” variants could be:

- **Low-copy SC101 version** of the same circuit — test whether lower copy reduces leak/noise while keeping enough signal for the phone/PCB.
- **TetR promoter strength swap** (weaker/stronger than proB) — tune TetR dosage vs leak and sensitivity.
- **RBS strength swap** for TetR or GFP — tune translation.
- **Extra tetO operator** or operator spacing changes — tighter repression.
- **GFP variant/tag** (sfGFP vs destabilized GFP) — trade signal vs response time.

Make one change at a time, state the hypothesis, and compare to #62561.
