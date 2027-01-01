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
