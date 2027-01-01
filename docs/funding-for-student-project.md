# Funding a Student-Led Biosensor Project

**Short answer:** you do not need a big grant to start. You need three buckets: (1) free/borrowed school-lab equipment, (2) a small amount for the plasmid and consumables, and (3) Hack Club for the PCB fabrication. Ask for specific items, not “money for my project.”

---

## 1. What you can do for $0

- Read the paper and annotate the #62561 GenBank map in Benchling.
- Write the proposal, project summary, and abstract.
- Design the PCB schematic/layout in KiCad or EasyEDA.
- Simulate the TIA and LED driver.
- Build the mathematical model and run the simulator.
- Make a mechanical sketch of the dark box/sample holder.
- Ask your teacher, counselor, and local labs for equipment and mentorship.

Do all of this before asking anyone for money. It shows you are serious and makes funding requests concrete.

---

## 2. Hack Club for the PCB

You already have the best hardware funding route: **Hack Club** will pay for the PCB fabrication if you document the process with time-lapses.

- Use it for the **PCB fabrication** (and ask whether they can also cover components, filters, or an enclosure; policies may vary).
- Keep a clean time-lapse record: schematic → layout → order → unboxing → soldering → bring-up → testing.
- Design a **modular carrier board** first so the first fab is cheap and useful.
- Keep the design open-source (KiCad files, BOM, firmware) — good for college applications and for the paper.

---

## 3. School and local funding

### Your school

- **Biology department / science budget:** ask your biology teacher whether the school can order the plasmid, competent cells, plates, and antibiotic through the school account. Schools often already have LB, plates, pipettes, incubator, and a plate reader.
- **LASA science research / science fair / PTA:** ask your counselor or science research coordinator whether there is a research fund, science fair budget, or PTA mini-grant. If you are at LASA, ask who coordinates the science research program and science fair.
- **DonorsChoose (or similar):** teachers can post classroom project requests for supplies; check current rules and whether your teacher is willing.
- **School clubs / robotics / makerspace:** may already have an Arduino/RP2040, multimeter, soldering iron, 3D printer, and filters/optics.

### Local labs and universities

- **UT Austin labs, iGEM team, and outreach programs:** a lab may gift a plasmid, competent cells, or plate-reader time, or let you use equipment with a mentor. Ask for specific help (“could we run our samples on your plate reader?”), not general funding.
- **Local biotech companies / Austin Community College / community labs:** sometimes donate supplies, equipment time, or mentorship.
- **Addgene plasmid fee:** $94 academic/nonprofit + shipping. A lab gift or school order may avoid or cover this. Addgene requires an institutional account/MTA — your mentor/school handles it.

---

## 4. Small grants and crowdfunding (check current eligibility)

These are examples to investigate; eligibility, deadlines, and rules change, so verify before applying:

- **Hack Club hardware/PCB support:** best fit for the reader.
- **Local community foundation / STEM education mini-grants:** search for Austin/Central Texas STEM education foundations, PTA grants, or corporate STEM giving; ask your counselor.
- **The Awesome Foundation:** local chapters give small no-strings micro-grants (often around $1,000); check whether there is an Austin chapter and current application rules.
- **Experiment.com / crowdfunding:** scientific crowdfunding; takes effort and may have fees; only worth it once you have a concrete budget and mentor.
- **Science fair / competition support:** some regional fairs, JSHS, or school programs offer travel/supply stipends; check with your coordinator.
- **University outreach programs:** some host high-school research stipends or summer programs; check current applications.

Be careful with anything that asks you to pay upfront or promises guaranteed publication. Real grants do not guarantee results.

---

## 5. What to ask for (specific budget tiers)

### Tier 0 — $0 to start

- Benchling, KiCad, simulation, proposal, PCB design.
- Borrow school pipettes, tips, tubes, plates, incubator, plate reader.

### Tier 1 — plasmid + consumables (roughly $100–$300)

- Addgene #62561: ~$94 + shipping (via school/lab).
- Competent cells: check school stock; commercial ~$50–$150, or lab-made.
- LB/agar, ampicillin/carbenicillin, plates, tips, tubes: often already in the lab; otherwise ~$50–$150.
- aTc/doxycycline/tetracycline standards: check lab stock; otherwise small amounts.
- Milk: grocery store.

### Tier 2 — reader prototype (roughly $50–$200+)

- PCB fab: Hack Club.
- MCU/ADC/photodiode/TIA modules, 470 nm LED, filters, temperature sensor, display/SD, enclosure, 3D printing: depends on what school/makerspace has.
- Filters are the item most worth buying properly; cheap colored plastic may work for a demo but not for a publishable characterization.

### Tier 3 — later

- Cell-free kit (~$100–$500) if you want paper strips or cell-free assays.
- Sequencing verification (small per-sample fee through lab/core).
- Custom integrated PCB Rev B.

---

## 6. How to write a funding request

Keep it to one page:

1. **Who you are and where you go.**
2. **One-sentence question.**
3. **What you already did** (paper read, map annotated, proposal, PCB schematic, model).
4. **Exactly what you need** (item, quantity, cost, vendor/link).
5. **Why it matters** (food safety, low-cost open-source reader).
6. **Safety and mentorship plan** (teacher/mentor, BSL-1, no environmental release).
7. **What you will give back** (open-source design, results, poster/paper, time-lapse).
8. **Ask for a specific amount or item**, not a vague “please support my project.”

Example:

> “I need $94 for Addgene plasmid #62561 plus shipping, and roughly $80 for competent cells and antibiotic plates. The school lab already has micropipettes, an incubator, and a plate reader. Hack Club will cover PCB fabrication. I will document the build and release the design and results openly.”

---

## 7. What not to do

- Do not order biological materials or Addgene plasmids without a mentor/school account.
- Do not spend money on a final integrated PCB before testing the modular version.
- Do not pay for “guaranteed publication” or predatory journal fees.
- Do not run a crowdfunding campaign before you have a concrete budget and mentor.
