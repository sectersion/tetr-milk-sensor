# Plasmid Design Tools and Workflow

**Short answer:** use **Benchling** as your main plasmid editor if you can get the free academic account; keep **SnapGene Viewer** or **ApE** as a backup; use **Addgene** and the **iGEM Registry** to find existing parts/plasmids instead of designing everything from scratch.

---

## 1. What you are actually designing

You are designing a **plasmid map** — a small circular piece of DNA — not a protein. For the MVP, the plasmid needs:

- a **backbone** (origin of replication + antibiotic selection marker)
- a **TetR gene** with a constitutive promoter (always ON) and a ribosome binding site (RBS)
- a **tetO operator** next to/overlapping the GFP promoter
- a **GFP gene** with an RBS and a terminator

You are reusing existing biological parts (TetR, tetO, GFP, promoters, terminators, backbone). The software is just the DNA editor and map viewer; it does not prove the biology will work.

---

## 2. Software options

| Tool | Cost | Best for | Notes |
| --- | --- | --- | --- |
| **Benchling** (https://www.benchling.com/) | Free academic plan; check current terms | All-in-one plasmid design, annotation, cloning simulation, primer design, sharing with a mentor | Browser-based; import GenBank/SnapGene files; best first choice if your school/mentor can get an academic account |
| **SnapGene** (https://www.snapgene.com/) | Paid; free **Viewer** | Standard lab plasmid maps; viewing/annotating GenBank and SnapGene files | Many labs use it; the free viewer can open files and show maps/features |
| **ApE** (A plasmid Editor) | Free, open-source | Simple local editing on Windows/Mac/Linux | Good free fallback; search for the current download from the University of Utah/Jorgensen lab |
| **Addgene** (https://www.addgene.org/) | Free database | Finding existing plasmids and maps | Search for TetR-GFP, tetO-GFP, pTet, and tetracycline reporter plasmids; download GenBank/SnapGene maps; ordering requires a lab/mentor and usually an MTA |
| **iGEM Registry** (https://registry.igem.org/) | Free | Standard biological parts and part sequences | Search for TetR, tetO, GFP, promoters, RBS, terminators, and backbones |
| **NEBcutter** (https://www.neb.com/en-us/tools-and-resources/interactive-tools/dna-sequences-and-maps-tool) | Free | Checking restriction sites | Useful if you plan restriction cloning |
| **NCBI Primer-BLAST** (https://ncbi.nlm.nih.gov/tools/primer-blast/) | Free | Checking primers | Use after you have a template sequence and a mentor to review |

---

## 2b. How to get Benchling (and what it actually is)

**Benchling is a browser-based molecular biology workspace** — not a downloadable desktop program. It combines a DNA sequence/plasmid editor, maps and annotations, cloning/primer tools, a lab notebook, and sharing/collaboration. It is **not** a biology simulator: it will not tell you whether your circuit works in E. coli; it tells you whether your DNA construct is built correctly.

1. Go to https://benchling.com/signup (or https://www.benchling.com/academic for the academic plan).
2. Sign up with your school email or Google account. Benchling has a free academic plan, but academic features/verification usually require a school/academic email (.edu or institutional); some features are limited to verified academic accounts. If your high school email is not accepted, ask your teacher or use a personal/free account and check what is available.
3. No install is required — it runs in the browser. There is an optional **Benchling Sync** desktop app for syncing files, but you do not need it for plasmid design.
4. Create a project/folder, then import the GenBank file: drag the .gb/.gbk file into Benchling, or use the import/create sequence option.
5. Open the sequence, inspect/annotate features, and use the molecular biology tools for restriction digests, primers, and cloning simulation.

**If Benchling academic access is a problem:**

- **SnapGene Viewer** (free; https://www.snapgene.com/snapgene-viewer): local Windows/Mac app for opening/annotating maps; SnapGene itself is paid but has a free trial.
- **ApE (A Plasmid Editor)** (free; https://jorgensen.biology.utah.edu/wayned/ape/): local Windows/Mac/Linux editor; download the zip, extract, run the .exe; Windows Defender may warn because it is unsigned.
- **NEBcutter** and **NCBI Primer-BLAST**: free web tools for restriction sites and primers.
- **Addgene/iGEM**: download maps/GenBank files; use with any of the above.
- **Our simulator** (`viz/sensor-sim.html`): for behavior predictions, not DNA editing.

---

## 3. Step-by-step workflow

1. **Find an existing plasmid first.** Search Addgene for a TetR-GFP or tetO-GFP reporter plasmid, and search the iGEM Registry for TetR/tetO/GFP parts. Do not design a whole plasmid from scratch if a characterized one already exists.
2. **Download the GenBank or SnapGene file** and open it in Benchling (or SnapGene Viewer/ApE).
3. **Annotate the features** and check the order and orientation: backbone, origin, selection marker, TetR gene + promoter + RBS, tetO + GFP promoter, GFP + RBS, terminator. Make sure tetO is next to/overlapping the GFP promoter, not inside the GFP coding sequence.
4. **Check the junctions and reading frame.** If you insert or fuse a part, confirm the start codon, RBS spacing, and stop codon.
5. **Simulate any cloning** in Benchling (restriction/ligation or Gibson) and design primers if needed. Export the map and sequence for your notebook and mentor.
6. **Have your mentor review the sequence** before ordering anything. Ordering DNA or cells requires a lab/mentor and safety approval.
7. **Sequence-verify** the plasmid after cloning; software maps are predictions, not proof.

---

## 4. Practical advice for a first project

- **Start from a gift/existing plasmid** if a lab has one; request it through your mentor.
- **Single plasmid vs two plasmids:** a single plasmid carrying both TetR and GFP is simpler to transform; two plasmids can be easier to tune but need two selection markers.
- **Keep a written map** (features, coordinates, orientation, source of each part) in your lab notebook or repo.
- **Do not order sequences for pathogens or toxins.** Use *E. coli* K-12 and standard TetR/tetO/GFP parts.
- **The simulator in this repo is separate from the plasmid editor.** Use Benchling/SnapGene to design the DNA; use `make sensor` / `viz/sensor-sim.html` to reason about the expected response.
