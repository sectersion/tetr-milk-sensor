# DNA Fabrication, Cost, and Transforming E. coli

**Plain-language answer:** you do not “implant” a plasmid like surgery. You **transform** *E. coli*: chemically treat cells so they briefly take up plasmid DNA from the tube, then select for the cells that kept it. DNA fabrication means ordering a DNA sequence from a synthesis company (or requesting an existing plasmid), not building it by hand.

---

## 1. How DNA fabrication works

DNA synthesis companies chemically make short single-stranded DNA pieces (**oligonucleotides**, or oligos), then assemble them into longer double-stranded DNA. You send them a digital sequence (GenBank/FASTA) and they ship DNA.

There are three practical routes for this project:

| Route | What you get | What you still have to do | Typical cost (list prices; get a quote) |
| --- | --- | --- | --- |
| **Existing plasmid** (Addgene or a lab gift) | A tube of purified circular plasmid DNA ready to transform | Transform, select, verify; maybe clone/modify if it is not exactly what you need | Addgene academic/nonprofit: about **$94 per plasmid plus shipping** (industry higher); a lab gift may be free; DNA prep extra if needed |
| **Gene fragment** (Twist, IDT gBlocks) | Linear double-stranded DNA fragment, typically 0.3–5 kb | Clone the fragment into a plasmid backbone (Gibson or restriction/ligation), transform, sequence-verify | About **$0.07–$0.09 per base** for fragments; 1 kb ≈ $70–$90; 3 kb ≈ $240–$330; plus cloning reagents and sequencing |
| **Cloned gene / whole plasmid service** (GenScript, Twist, etc.) | Gene or plasmid already cloned and prepped by the vendor | Transform and verify; check the construct map carefully | Cloned gene services can start around **$89–$200+ per construct**; complex/long constructs cost more (often several hundred to $1,000+). Get a quote |

Other costs:

- **Primers/oligos:** roughly $10–$30 each, depending on vendor and purification.
- **Competent cells:** commercial chemically competent *E. coli* K-12 often tens to ~$150; a lab may make them in-house for less.
- **Cell-free kit** (optional first biology step): roughly $100–$500 depending on kit/size; get a quote.
- **Sequencing verification:** usually a small per-sample fee through a lab/core facility; your mentor/lab handles the account.
- **Consumables:** pipette tips, tubes, agar plates, antibiotics, LB/SOC media, glycerol stocks, bleach/autoclave waste.
- **Custom PCB reader (if you build one):** a few prototype boards are often ~$5–$50; components, filters, LED/photodiode, enclosure, and connectors can be ~$50–$200 total depending on design. This is rough and depends on what you already own.

**Important:** prices change, academic discounts exist, and shipping/import/quoting vary. Always get a current quote and order through your mentor/lab. Synthesis companies screen sequences for safety/security; you cannot order pathogen or toxin sequences.

---

## 2. What you actually order

### Option A — Request an existing plasmid (cheapest and fastest)

Find a characterized TetR/tetO-GFP plasmid on Addgene (or ask a local lab). Request it through your mentor/institution; Addgene usually requires a material transfer agreement (MTA). You receive purified plasmid DNA. This is the best first move if a suitable plasmid exists.

### Option B — Order a gene fragment and clone it yourself

You design the DNA sequence in Benchling/SnapGene, order a linear fragment (e.g., TetR + promoter + tetO-GFP cassette), and insert it into a plasmid backbone using **Gibson assembly** (overlapping DNA pieces joined by an enzyme mix) or restriction/ligation. Then transform, select, and sequence-verify. This is real cloning work; it needs mentor/lab support.

### Option C — Order a fully cloned plasmid

Some vendors clone your gene into a plasmid for you. It costs more, but you receive ready-to-transform plasmid DNA. You still need to check the map, verify the sequence, and make sure the backbone/selection marker fits your experiment.

**If you are testing variants** (different promoters, RBS strengths, GFP variants, plasmid copy numbers), you might order 2–5 constructs and test them side by side. You do not need “a bunch” of plasmids just to start; one working construct is enough for the baseline.

---

## 3. How to put a plasmid into *E. coli* (transformation)

“Implant” is not the technical word; the process is **transformation**. The plasmid is not inserted into the chromosome — it stays as a small circular piece of DNA inside the cell, and daughter cells inherit it when the cell divides.

### Materials

- Chemically competent *E. coli* K-12 (e.g., DH5α, TOP10, JM109 — non-pathogenic, BSL-1)
- Plasmid DNA
- Ice, 42 °C water bath or heat block
- SOC or LB recovery medium
- Agar plates with the selection antibiotic that matches the plasmid’s resistance gene
- Spreaders, pipettes, tubes, 37 °C incubator/shaker

### Typical heat-shock protocol

1. Thaw chemically competent cells on ice. Add a small amount of plasmid DNA (often 1–5 µL) to 50–100 µL of cells; mix gently.
2. Incubate on ice for 20–30 minutes.
3. **Heat shock** at 42 °C for about 30–45 seconds, then put immediately back on ice for 2 minutes. This briefly opens the cell membrane so DNA can enter.
4. Add 500 µL–1 mL of SOC or LB recovery medium; incubate at 37 °C with shaking for about 1 hour so the cells recover and express the antibiotic-resistance gene.
5. Spread a portion (e.g., 50–100 µL) on an agar plate containing the selection antibiotic. Include a **no-DNA control** (cells only, no plasmid) on the same antibiotic plate.
6. Incubate the plates upside down at 37 °C overnight (about 16–24 hours).
7. Only cells that took up the plasmid survive and form **colonies**. Each colony is a clone derived from one transformed cell. Pick one colony and grow it in liquid medium with antibiotic.
8. Make a **glycerol stock** (mix culture with sterile glycerol and freeze at −80 °C) so you do not have to re-transform every time.

Always follow your mentor’s/lab’s exact protocol and safety rules; volumes and times vary by strain and competent-cell product.

### What you should see

- **No-DNA control plate:** no colonies (or very few background colonies).
- **Plasmid + cells plate:** colonies; each is a transformant.
- **Liquid culture:** cloudy growth in antibiotic medium.
- **Sensor test:** no drug → low GFP; doxycycline/tetracycline → increased GFP; aTc positive control → GFP.

### Selection marker warning

Do **not** use tetracycline resistance as your plasmid selection marker when the thing you are detecting is tetracycline/doxycycline — the selection drug would interfere with the assay. Use a different marker such as ampicillin, kanamycin, chloramphenicol, or spectinomycin. Also note ampicillin breaks down over time, so use fresh plates and check growth.

### If you have two plasmids

Use compatible origins of replication and two different selection markers, or combine the TetR and reporter cassettes into one plasmid. Co-transformation is possible but adds complexity; one plasmid is simpler for a first project.

---

## 4. How to verify the plasmid is right

- **Colony PCR** or **restriction digest** to check the insert size.
- **Sanger sequencing** of the cloned region (the real proof).
- **Functional test:** GFP response to doxycycline/tetracycline and aTc, with no-drug and no-plasmid controls.
- Keep the sequence file, map, and lab notebook record.

---

## 5. Is “phone readable” the actual research thing?

No — the **biology/assay** is the core research question; the phone or PCB is the **readout/instrument**. A phone camera is one low-cost readout option. A custom PCB fluorometer can be a stronger hardware contribution if you characterize it properly.

A publishable framing could be:

> “A low-cost open-source fluorometer for a TetR-GFP whole-cell biosensor: detection of doxycycline in milk and comparison with a plate reader.”

The research contribution is the **validated measurement**: limit of detection, dynamic range, milk matrix effects, reproducibility, specificity, and comparison with a standard plate reader. “Phone readable” alone is not a biology result; it is an engineering choice. A custom PCB reader with good optics, stable LED current, a photodiode/ADC, ambient-light rejection, and a sealed sample chamber could be a real engineering contribution — especially if you open-source the design and validate it against a plate reader and real milk samples.

---

## 6. Safety

- *E. coli* K-12 only, BSL-1, with teacher/mentor approval.
- Wear gloves and lab coat; bleach/autoclave bacterial waste; wash hands.
- Handle doxycycline/tetracycline standards as chemicals; avoid skin contact; dispose properly.
- No clinical samples, pathogens, toxins, or self-experimentation.
- Grocery-store milk only; do not test raw milk from unknown sources.
- Keep liquids away from electronics; use a sealed sample chamber and low-voltage hardware.
- Get written approval before ordering DNA, culturing bacteria, or running assays.

---

## 7. Price sources (list prices; check current quotes)

- Addgene plasmid pricing: https://help.addgene.org/hc/en-us/articles/205440139-Is-there-a-cost-for-requesting-plasmids
- Twist Gene Fragments: https://www.twistbioscience.com/products/genes/fragments
- IDT gBlocks: https://www.idtdna.com/pages/products/genes-and-gene-fragments/double-stranded-dna-fragments/gblocks-gene-fragments
- GenScript gene synthesis: https://www.genscript.com/en-US/services/molecular-biology/gene-synthesis
