# How to Learn Plasmid and Biosensor Design

You already understand the core Tet-Off logic. The next step is to turn that understanding into **design skill**: reading maps, choosing parts, predicting behavior, and building/testng variants. The fastest way is a mix of short theory, map-reading practice, in-silico design, and small wet-lab tests with a mentor.

---

## 1. The four skills to build

1. **DNA/parts literacy:** promoters, operators, RBS, CDS, terminators, origins, selection markers, reading frames, orientation.
2. **Map/sequence tools:** Benchling, SnapGene Viewer, Addgene/iGEM, GenBank/FASTA, restriction maps, primer design.
3. **Circuit/design logic:** sensor protein + promoter/operator + output; leak vs dynamic range; copy number; host; tuning; controls.
4. **Build/test/characterize:** cloning/assembly, transformation, selection, fluorescence/OD600, standard curves, replicates, Hill fit, LOD, reporting.

You do not need to master all four before starting. Learn a little, design something small, test it, repeat.

---

## 2. Stage 0 — Fill the fundamentals (1–2 weeks)

You already know DNA -> mRNA -> protein and Tet-Off. Make sure you can explain:

- Promoter vs operator vs RBS vs CDS vs terminator
- Constitutive vs inducible promoters
- Repressor vs activator
- Plasmid backbone, origin, copy number, selection marker
- Transformation, competent cells, antibiotic selection
- Transcription/translation and why RBS strength matters
- Why high copy can mean more signal but more leak/noise

Resources:

- OpenStax Biology 2e: gene expression and gene regulation chapters
- Addgene Plasmids 101 guides
- iGEM Registry help/parts pages
- Your own docs: docs/rogers-2015-plain-english.md and docs/pjkr-h-tetr-analysis.md

Check yourself: explain why #62561 is OFF without drug and ON with aTc, and why the TetR promoter was missing from the Addgene feature table.

---

## 3. Stage 1 — Read maps and papers (1–2 weeks)

Practice on real plasmids:

1. Import references/pJKR-H-tetR-addgene-62561.gbk into Benchling.
2. Annotate the missing proB promoter and the strong RBS upstream of TetR.
3. Label: AmpR, pUC ori, rrnB T1 terminator, tetO #1, PLtetO-1 promoter, tetO #2, sfGFP, RBS, TetR, T7 terminator.
4. Export a new GenBank and compare with the original.
5. Do the same for one more plasmid, e.g. a low-copy or two-plasmid TetR/tetO-GFP system from Addgene or iGEM.

Read:

- Rogers et al. 2015 (your plain-language guide + Figures 1, 2, 4, 6 and Methods)
- Lutz and Bujard 1997 (the PLtetO-1 / TetR promoter system)
- Addgene “How to read a plasmid map” / Plasmids 101
- iGEM Registry pages for TetR, tetO, GFP, promoters, RBS, terminators, backbones

Check yourself: point to every feature on the #62561 map and say what it does; find what is missing or mis-annotated.

---

## 4. Stage 2 — Learn the tools (2–3 weeks, no lab needed)

### Benchling

- Create a free academic account if possible.
- Practice: import GenBank, view/edit sequence, annotate features, check reverse complement, reading frames, restriction digest, primer design, Gibson/restriction cloning simulation, export GenBank.
- Use Benchling’s help/academy tutorials; do not just watch — repeat on #62561.

### SnapGene Viewer / ApE

- Open the Addgene .gb/.dna file; inspect features, restriction sites, sequence.
- Learn what a feature arrow means (direction, coordinates, strand).

### Addgene / iGEM

- Search for parts; read “Purpose,” “Vector type,” “Growth in Bacteria,” “Promoter,” “Resistance,” “Copy number,” “Insert.”
- Download maps/GenBank; compare two candidates.

### Simulation/model

- Use the sensor simulator in viz/sensor-sim.html and make sensor.
- Change parameters and predict leak, dynamic range, half-max, high-dose drop.
- Learn basic Hill function: response = basal + (max - basal) * D^n / (K^n + D^n).

Check yourself: design a variant in Benchling (do not order it) and explain every change.

---

## 5. Stage 3 — Design exercises (no lab)

Do these on paper/in Benchling; each should produce a one-page design spec:

1. **Low-copy SC101 variant of #62561:** replace pUC origin with SC101; keep AmpR; predict leak/signal; list primers/Gibson overlaps; check compatibility.
2. **Promoter/RBS swap:** choose a weaker or stronger TetR promoter or RBS; predict effect on leak, sensitivity, and response time.
3. **Extra tetO operator:** add a third tetO or change spacing; predict tighter repression.
4. **Two-plasmid system:** TetR plasmid + tetO-GFP reporter; choose compatible origins (e.g. ColE1 + p15A) and different resistance markers; compare with one plasmid.
5. **New analyte sensor:** pick a natural regulator (e.g. ArsR for arsenic, MerR for mercury, CadC for cadmium, LacI for IPTG, AraC for arabinose). Find its operator/promoter; design a GFP reporter circuit; list controls and safety.
6. **Kill switch/biocontainment:** design a simple containment circuit for a future environmental sensor; explain why it is not optional.

For each: input, sensor protein, promoter/operator, output, host, copy number, selection, expected OFF/ON, failure modes, controls, tests.

---

## 6. Stage 4 — Build and test a small variant (with mentor)

Do not start with a huge custom plasmid. Start with one small change:

- Order a gene fragment or cloned plasmid for one variant (e.g. low-copy SC101 version, or a promoter/RBS swap).
- Transform *E. coli* K-12/DH5alpha, select, verify, and compare side by side with #62561.
- Measure aTc and doxycycline/tetracycline dose-response, time course, and leak.
- Keep a lab notebook and raw data.

What you learn here is worth more than ten more papers: cloning junctions, transformation, colony selection, controls, noise, and failure modes.

---

## 7. Stage 5 — Biosensor design principles

### The basic design equation

Biosensor = **input molecule** -> **sensor protein/RNA** -> **DNA promoter/operator** -> **output protein (GFP)**.

Design questions:

- What molecule do you want to detect?
- Is there a natural sensor protein or riboswitch for it?
- What promoter/operator does it control?
- What is the output (GFP, enzyme, color)?
- What host (E. coli K-12, Bacillus subtilis, cell-free)?
- What copy number/origin and selection marker?
- What are basal/leak, max output, dynamic range, half-max, Hill coefficient, response time?
- What interferes (milk, pH, temperature, other chemicals)?
- What controls prove the signal is real?
- What is the safety/containment plan?

### Natural sensor families to know

- **TetR family:** TetR (tetracycline/doxycycline), TtgR (flavonoids/phenol), AcuR (acrylate), MphR (erythromycin), etc.
- **LacI family:** LacI (IPTG/lactose), GntR, etc.
- **AraC family:** AraC (arabinose).
- **Metal sensors:** ArsR (arsenic), MerR (mercury), CadC (cadmium), CueR (copper), ZntR (zinc).
- **Two-component systems:** membrane sensor + response regulator (e.g. nitrate, phosphate).
- **Riboswitches:** RNA that binds a small molecule and changes translation/transcription.
- **Biosensors for pathogens:** detect metabolites/quorum signals/toxins/enzymes; phage/aptamer/CRISPR-based detection for specific bacteria.

### If no natural sensor exists

- Find a related protein and engineer specificity (directed evolution, rational mutation) — advanced.
- Use a riboswitch or aptamer — depends on molecule.
- Use an enzyme cascade that converts the target into a molecule a known sensor detects — clever but complex.
- Computational protein design (e.g. RFdiffusion/ProteinMPNN-type tools) — advanced, later.

For your first project, use existing TetR/tetO; for the next, pick a natural sensor like ArsR/MerR/CadC and build a simple reporter.

---

## 8. Resources

- **Benchling** help/academy and molecular biology tools
- **SnapGene** tutorials and viewer
- **Addgene** Plasmids 101, plasmid maps, protocols
- **iGEM Registry** parts and projects
- **OpenStax Biology 2e** (gene expression/regulation)
- **Rogers et al. 2015** (this paper)
- **Lutz and Bujard 1997** (Tet system)
- **NEBcutter / NCBI Primer-BLAST** (restriction sites/primers)
- **Your repo docs:** pjkr-h-tetr-analysis.md, rogers-2015-plain-english.md, plasmid-design-tools.md, dna-fabrication-and-transformation.md, pcb-reader-engineering-design.md

---

## 9. A 6-week learning plan

- **Week 1:** annotate #62561 in Benchling; read Rogers 2015; explain every part.
- **Week 2:** Benchling tutorials: import, annotate, digest, primers, Gibson simulation; compare #62561 with another plasmid.
- **Week 3:** design low-copy SC101 variant + promoter/RBS variant; write one-page design specs; simulate.
- **Week 4:** design a two-plasmid system and a new-analyte sensor (ArsR or LacI); list controls/safety.
- **Week 5:** mentor review; pick one small variant; get quote; plan transformation/assay.
- **Week 6:** build/test if approved; document; compare with #62561.

---

## 10. Safety and responsible design

- BSL-1 organisms only, with mentor approval.
- No pathogens, toxins, clinical samples, or environmental release.
- Use synthesis companies’ screening and institutional approval.
- Design containment/kill switches for any environmental sensor idea.
- Keep raw data, protocols, and design files; report honestly.
