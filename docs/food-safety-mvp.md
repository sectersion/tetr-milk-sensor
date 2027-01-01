# Food-Safety MVP: A TetR-Based Bacterial Sensor for Tetracycline/Doxycycline Residues

**Working title:** *Can engineered E. coli detect tetracycline/doxycycline residues in milk using a TetR-controlled GFP reporter?*

**Author:** Oliver Bigbee (draft — edit freely)

**Status:** Stage 0 — computational design and proposal

---

## 1. The question

Can we engineer a non-pathogenic bacterium (*E. coli* K-12) that turns green when tetracycline or doxycycline is present in a liquid sample (buffer, water, or diluted milk), and how low a concentration can it detect?

**Why it matters:** Tetracyclines are a class of antibiotics (drugs that kill or slow bacteria). They are used in livestock and human medicine. Leftover antibiotic in food (called **residue**) is a food-safety concern because it can contribute to antibiotic resistance (when bacteria learn to survive drugs) and affect people. Existing tests exist (ELISA, lateral-flow strips, LC-MS), but a simple, low-cost biological sensor could be a useful proof of concept.

**MVP goal:** Build a design + model + (if lab access) a working *E. coli* GFP sensor that responds to doxycycline/tetracycline.

---

## 2. Plain-language background

- **DNA** is the instruction book. A **gene** is one instruction (usually "make this protein").
- **RNA** is a temporary copy of a gene.
- **Protein** is the machine built from the RNA. **Gene expression** = DNA → RNA → protein.
- A **promoter** is a DNA switch that turns a gene on or off.
- A **repressor** is a protein that blocks a promoter. **TetR** is a repressor protein.
- **tetO** is the DNA sequence (operator) where TetR binds.
- **Tetracycline/doxycycline** are antibiotic molecules. When doxycycline binds TetR, TetR changes shape and lets go of tetO, so the gene turns ON. This is the **Tet-Off** system.
- **GFP** (green fluorescent protein) is a protein that glows green under blue light. It is an easy **reporter** (output you can see).
- A **plasmid** is a small circular piece of DNA that you can put into bacteria. **Transformation** is the process of putting a plasmid into bacteria.
- **30S ribosome** (the small half of the bacterial protein-building machine): tetracyclines work by binding this machine and stopping protein production.
- **E. coli K-12** is a non-pathogenic lab strain (safe, BSL-1: basic lab safety level).
- **BSL-1** means a basic lab with non-pathogenic organisms, gloves, lab coat, and bleach for waste.

---

## 3. Circuit design

Two genes on one plasmid (or two plasmids):

1. **TetR** — always expressed from a constitutive promoter (a promoter that is always ON). This makes TetR protein all the time.
2. **GFP** — controlled by a **tetO promoter** (a promoter that TetR blocks).

Behavior:

- **No doxycycline/tetracycline:** TetR binds tetO → GFP is OFF → cells are not green.
- **Doxycycline/tetracycline present:** drug binds TetR → TetR releases tetO → GFP is ON → cells glow green.

Optional improvement: use **aTc** (anhydrotetracycline, a non-antibiotic tetracycline-like molecule) as a positive control because it is a strong TetR inducer and not an antibiotic.

**Controls:**
- Blank (no drug) → should be OFF.
- Positive control (known doxycycline or aTc) → should be ON.
- Negative control (no plasmid / no GFP) → no green.
- Milk-only control → check autofluorescence and matrix effects.
- Replicates: at least 3 per condition.

---

## 4. Simple model

Let $D$ = doxycycline concentration, $K$ = concentration at half-maximal response, $n$ = cooperativity (Hill coefficient), $L$ = leakage (OFF-state expression), $A$ = max expression.

Promoter activity:

$$P(D) = L + (A - L) \frac{D^n}{K^n + D^n}$$

Reporter dynamics:

$$\frac{dG}{dt} = \alpha P(D) - \gamma G$$

where $G$ = GFP amount, $\alpha$ = production rate, $\gamma$ = degradation/dilution rate.

Readout: fluorescence per cell (or per OD600, the optical density measuring how many bacteria are in the sample).

**Questions to simulate:**
- What $K$ and $n$ give a useful detection range (e.g., 0.01–10 µg/mL)?
- How low can $D$ go before the signal is lost in leakage/noise?
- How long after adding drug does GFP turn on?
- What happens if milk reduces the effective drug concentration or adds background fluorescence?

---

## 5. Three-stage plan

### Stage 1 — Computational MVP (no lab needed, 1–2 weeks)

- Design plasmid map in Benchling or SnapGene.
- Write the model (Go, Python, or a spreadsheet) and plot dose-response and time course.
- Add the interactive sensor visualizer (`viz/sensor-sim.html`) or make a simple page.
- Write a 2-page proposal and show your biology teacher.
- Deliverable: circuit diagram + model + predictions + experimental plan.

### Stage 2 — Cell-free MVP (with mentor/community lab, 2–4 weeks)

- Use a cell-free transcription/translation kit (a "cell soup" that makes protein from DNA without living cells).
- Add TetR/GFP plasmid DNA + doxycycline standards.
- Measure GFP fluorescence with a plate reader or LED/photodiode reader.
- Compare with model.

### Stage 3 — E. coli GFP MVP (school/community lab, 4–6 weeks)

- Transform *E. coli* K-12 with the TetR-GFP plasmid.
- Select on agar plates with antibiotic (the plasmid carries a resistance gene).
- Grow liquid cultures, add doxycycline/tetracycline standards, measure fluorescence.
- Test in buffer first, then diluted milk (milk has proteins/fats that can scatter light and bind drugs).
- Compare with model; include controls and replicates.

**Later extension:** replace GFP with a secreted reporter (e.g., alkaline phosphatase, or a secreted enzyme in *Bacillus subtilis*) or an exported RNA barcode, so you can read the medium without lysing cells. This is harder; keep it as Stage 4.

---

## 6. What "lab access" means

You do **not** need a professional research lab for Stage 1. For Stages 2–3, you need some version of:

- **Basic BSL-1 teaching lab:** bench space, micropipettes and tips, microcentrifuge tubes, agar plates, incubator/shaker, autoclave or bleach waste, fridge/freezer, gloves/lab coat.
- **For E. coli work:** chemically competent *E. coli* K-12, plasmid DNA, antibiotic selection, sterile technique, incubator, spectrophotometer or plate reader, blue-light/fluorescence reader.
- **For cell-free work:** cell-free kit, plasmid DNA, doxycycline standards, pipettes, fluorescence reader (plate reader or LED + photodiode).
- **Mentor/biosafety approval:** a teacher or lab mentor who knows the safety rules.

If your school lab lacks equipment, options near Austin:
- Ask your biology teacher what equipment the school has (even a basic teaching lab can do transformation and GFP).
- Look for UT Austin outreach programs, the UT Austin iGEM team, synthetic-biology labs, or local biotech companies that host students.
- Look for community labs / makerspaces / science outreach programs in Austin.
- Start with Stage 1 and a cell-free kit if you can afford/borrow one; cell-free is safer and smaller-scale than culturing bacteria.

If none of that works, Stage 1 (computational design + model + visualizer + literature comparison) is still a legitimate project.

---

## 7. How organelles / "implanting" actually work

For this MVP, **you do not need an organelle**. The sensor is just a plasmid inside *E. coli*; the cell's own machinery makes TetR and GFP.

If you later want a synthetic organelle:

- **Genetic route (easiest in bacteria):** synthesize/order DNA encoding proteins that self-assemble into a compartment. Examples: **protein cages** (encapsulin), **bacterial microcompartments** (carboxysome shell proteins), **biomolecular condensates** (proteins that cluster together), or **outer membrane vesicles (OMVs)** (little bubbles *E. coli* naturally sheds). You transform the DNA; the cell builds the organelle itself.
- **Exogenous route (harder):** make a lipid vesicle/lipid droplet in a tube, load it with cargo, and deliver it into cells (uptake/electroporation/microinjection). This is done in research (e.g., dextran-lipid droplets) but is much harder for a first project.
- **Eukaryotic synthetic organelle:** e.g., a condensate anchored to mitochondria (the "recordanelle" idea); much more advanced.

So "synthesize DNA that makes *E. coli* make the organelle" is the standard genetic route. For the food-safety MVP, skip the organelle and focus on the TetR-GFP circuit.

---

## 8. Safety

- Use *E. coli* K-12 (non-pathogenic, BSL-1).
- Wear gloves and lab coat; wash hands; bleach all bacterial waste; autoclave or dispose per school rules.
- Handle tetracycline/doxycycline standards carefully; avoid skin contact/ingestion; dispose as chemical waste.
- Do not culture clinical/environmental samples without mentor/biosafety approval.
- Do not synthesize pathogen sequences or toxins.
- Get teacher/mentor approval before any wet-lab work.

---

## 9. Glossary

| Term | Plain meaning |
| --- | --- |
| DNA | Instruction book for the cell |
| RNA | Temporary copy of a gene |
| Protein | Molecular machine made from a gene |
| Gene expression | DNA → RNA → protein |
| Promoter | DNA switch that turns a gene on/off |
| Operator / tetO | DNA sequence where TetR binds |
| Repressor / TetR | Protein that blocks a promoter |
| Plasmid | Small circular DNA put into bacteria |
| Transformation | Putting DNA into bacteria |
| Reporter / GFP | Easy-to-see output protein; GFP glows green |
| 30S ribosome | Small half of the bacterial protein-building machine |
| Antibiotic | Drug that kills/slows bacteria |
| Residue | Leftover drug in food/water |
| BSL-1 | Basic lab safety level for non-pathogenic organisms |
| Cell-free system | Cell extract that makes proteins without living cells |
| Organelle | Tiny compartment inside a cell |
| OMV | Outer membrane vesicle; a small bubble E. coli sheds |
| aTc | Anhydrotetracycline; non-antibiotic TetR inducer |
| OD600 | Measure of how cloudy a bacterial culture is (cell density) |

---

## 10. References to read

- OpenStax Biology 2e — chapters on gene expression and gene regulation.
- Addgene — plasmid and TetR/Tet-On/Tet-Off guides.
- iGEM registry — TetR, GFP, promoter/operator parts.
- Reviews on whole-cell bacterial biosensors and tetracycline detection in food.
- Benchling/SnapGene tutorials — plasmid design.

---

## 11. Tonight's writing checklist

1. Fill in the title/question/hypothesis sections.
2. Draw the circuit (TetR + tetO-GFP) by hand or in a tool.
3. Write the model equations and choose placeholder numbers for $K$, $n$, $L$, $A$, $\alpha$, $\gamma$.
4. List the experiment steps and controls.
5. Write what you need from a mentor/lab.
6. Bring 1 page to your teacher and ask: "Is this biologically sensible, and what equipment could we use?"
