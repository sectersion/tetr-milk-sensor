# pJKR-H-tetR Circuit Card

**What it is:** A plasmid that implements an entire cell sensor: it detects tetracycline and doxycycline and produces green light when either is present.

**Plasmid:** pJKR-H-tetR (Addgene #62561), 4077 bp, high-copy  
**Host:** *E. coli* K-12 / DH5α (BSL-1)  
**Readout:** sfGFP fluorescence — blue light in, green light out

## Parts

| Part | Location (bp) | Job |
|---|---:|---|
| AmpR | 59–919 | Ampicillin/carbenicillin resistance gene. Makes beta-lactamase, which breaks down the antibiotic so plasmid-carrying cells survive selection. |
| pUC ori | 1090–1678 | Origin of replication. DNA sequence that recruits the cell's replication machinery so the plasmid gets copied; this is a high-copy origin. |
| rrnB T1 terminator | 1937–2023 | Stop sign for RNA polymerase before the GFP cassette. |
| tetO operators | 2185–2203; 2210–2228 | TetR binding sites. When TetR binds here, it blocks the GFP promoter. |
| PLtetO-1 promoter | 2185–2258 | Promoter for GFP. RNA polymerase landing pad; blocked by TetR bound to tetO. |
| g10 RBS | 2271–2296 | Ribosome binding site for sfGFP. The ribosome lands here to start translation. |
| sfGFP | 2297–3010 | Superfolder green fluorescent protein. Absorbs blue light (~470–490 nm) and emits green light (~510 nm); the reporter. |
| proB promoter (approx.) | 3100–3298 | Always-on (constitutive) promoter for TetR. Keeps TetR supplied so the brake is present. |
| TetR RBS | 3299–3318 | Ribosome binding site for TetR. The existing annotation marks the core at 3303–3311. |
| TetR | 3319–3942 | Tetracycline repressor protein. Binds tetO and blocks GFP expression; releases when doxycycline/tetracycline binds it. |
| T7 terminator | 3996–4043 | Stop sign for RNA polymerase after TetR. |

## How the switch works

1. **No drug:** proB makes TetR mRNA → ribosome makes TetR protein → TetR binds tetO → PLtetO-1 is blocked → sfGFP is off → no green light.
2. **Doxycycline or tetracycline present:** drug binds TetR → TetR releases tetO → RNA polymerase transcribes sfGFP → ribosome translates at the g10 RBS → sfGFP folds → blue light in, green light out.
3. **Selection:** cells that took up the plasmid make AmpR and survive on ampicillin/carbenicillin; cells without the plasmid die.

## One correction to keep straight

**tetO is where TetR binds — not where the ribosome binds.** The ribosome binds the **RBS** (the g10 RBS for GFP and the TetR RBS for TetR). TetR blocks the **promoter**, which stops transcription before the ribosome ever gets a GFP mRNA to translate.

## Limits

- This is a design/annotation card, not lab data.
- Milk performance has not been tested yet.
- The proB promoter boundaries are approximate and should be checked against the paper before cloning.
- Only BSL-1 *E. coli* K-12/DH5α and grocery-store milk are in scope; no pathogens or clinical samples.
