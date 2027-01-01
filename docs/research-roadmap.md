# How Research Works and How to Publish This Project

**For:** Oliver Bigbee  
**Project:** TetR-based E. coli sensor for tetracycline/doxycycline residues in milk  
**Status:** Stage 0 — proposal and computational design

---

## 1. What a research paper actually is

A research paper is not a book report or a diary of what you did. It is a **structured argument** that answers one question with evidence.

Most biology papers follow **IMRaD**:

| Section | What goes in it |
| --- | --- |
| **Abstract** | Short summary: question, method, main result, conclusion |
| **Introduction** | What is already known; what is missing; your question and hypothesis |
| **Methods** | Exactly what you did, so someone else could repeat it |
| **Results** | What you measured, shown in figures/tables, with controls and statistics |
| **Discussion** | What the results mean, what went wrong, what is still unknown |
| **References** | The papers you built on |

A paper is also a **claim that other scientists can check**. That is why controls, replicates, and raw data matter. A result that cannot be repeated is not useful.

**Peer review:** Before a journal publishes a paper, other scientists read it and criticize it. You usually revise and resubmit. This can take months. Rejection is normal, not a sign that you are bad at science.

---

## 2. How academic research actually works

The real cycle is messy and repeats:

1. **Ask a question** that is small enough to test.
2. **Read what is already known** (literature review). Find out whether your question is already answered.
3. **Make a hypothesis** — a testable prediction.
4. **Design an experiment** with controls, replicates, and a way to measure the result.
5. **Get access, training, and approval** — mentor, lab space, safety rules, money/parts.
6. **Run a pilot**, fail, debug, and repeat.
7. **Collect data** carefully and keep a lab notebook.
8. **Analyze** the data, make figures, compare with your prediction.
9. **Write and present** — poster, talk, preprint, or paper.
10. **Get feedback**, revise, and submit.

Important realities:

- **Most experiments fail the first time.** That is normal.
- **A mentor is not optional for wet-lab work.** You need someone trained in the lab and responsible for safety.
- **Authorship:** people who do the work, analyze it, and write it are authors. A mentor who supervises and edits may be a senior author. Do not put someone on a paper who did not contribute.
- **Novelty matters for journals.** A paper needs to add something new — a new measurement, method, comparison, or insight. Repeating a known experiment is great for learning but is not automatically publishable.
- **Research is a team activity.** Labs share protocols, plasmids, equipment, and criticism.

---

## 3. What "publishing" can mean at your stage

These are different levels. They are all real, but they are not the same thing.

| Venue | What it is | How hard? |
| --- | --- | --- |
| **School / regional science fair** | Poster or report judged by teachers/scientists | Good first step; low barrier |
| **Regeneron ISEF pathway** | International fair through affiliated regional fairs | Competitive; strong data/project needed |
| **JSHS** | Junior Science and Humanities Symposium: regional talks/posters | Competitive; check current eligibility |
| **iGEM** | Team synthetic-biology competition with a wiki, poster, and presentation | Team-based; can be a great fit |
| **High-school journals** (e.g., *Journal of Emerging Investigators*) | Peer-reviewed journals for middle/high-school research | Real peer review; check current requirements |
| **Preprint** (e.g., bioRxiv) | Public draft before journal review | Needs a mentor and careful screening |
| **Professional journal** | Peer-reviewed research journal read by scientists | Hardest; needs strong novelty, rigorous data, mentor, and usually a lab |

**Be realistic:** a high-school freshman can absolutely do real research and publish, but usually with a mentor and real data. A design document alone is a **proposal**, not a paper. A poster at a fair is a legitimate first public research output.

---

## 4. Is this project publishable?

**The honest answer:** a plain "we built a TetR-GFP sensor for tetracycline" is probably **not novel enough** for a professional journal, because TetR-GFP reporter systems and tetracycline biosensors already exist.

But there are publishable angles if you do the work and get real data:

- **Milk matrix effect:** How do milk proteins/fats affect detection? What is the limit of detection in buffer vs skim milk vs whole milk? Does simple dilution or filtering help?
- **Low-cost readout:** Build a simple LED + photodiode or phone-camera fluorescence reader and compare it with a plate reader.
- **Model-guided design:** Predict detection limit and response time from a model, then test the predictions.
- **Specificity:** Compare tetracycline vs doxycycline vs other antibiotics; does the sensor give false positives?
- **Field-style stability:** How long does the assay keep working? Can it work at room temperature?
- **Cell-free paper strip:** Harder, but a strong applied angle if you can make it work.

A realistic first paper title might be:

> *A low-cost cell-free TetR-GFP assay for doxycycline residues in milk: detection limit and matrix effects*

That needs real experiments, controls, and at least 3 replicates per condition. A computational-only project can be a strong proposal or competition entry, but it is usually not enough by itself for a peer-reviewed biology paper.

---

## 5. What you actually need to do

### Phase A — Finish the proposal (1–2 weeks, no lab)

- [ ] Write a one-page question and hypothesis.
- [ ] Draw the plasmid map: TetR gene, promoter, tetO, GFP gene, backbone, selection marker.
- [ ] Finish the model (dose-response and time course).
- [ ] List controls: blank, positive control (doxycycline or aTc), no-plasmid control, milk-only control.
- [ ] List equipment, consumables, and rough budget.
- [ ] Write a one-page safety plan for your teacher/mentor.
- [ ] Show it to your biology teacher and ask for feedback.

### Phase B — Literature review (1–2 weeks, no lab)

- [ ] Find 10–15 sources: TetR/TetO papers, GFP reporters, tetracycline detection in milk, bacterial biosensors, food-safety limits.
- [ ] Make a table: paper, question, sensor design, sample type, detection limit, what is still missing.
- [ ] Write 1–2 pages: "What is known / what is missing / what my project adds."
- [ ] Use free sources: PubMed Central, Google Scholar, Addgene, iGEM Registry, NCBI.

### Phase C — Find a mentor and lab access (parallel, start now)

- [ ] Ask your biology teacher what equipment the school has.
- [ ] Contact UT Austin outreach programs, the UT iGEM team, synthetic-biology labs, and local biotech/community labs.
- [ ] Ask specifically for: a mentor, BSL-1 bench space, a plate reader or fluorescence reader, and help ordering DNA/plasmids.
- [ ] Ask whether a **cell-free kit** is possible first. It is safer and simpler than growing bacteria.
- [ ] Do not order organisms or DNA until your mentor/school approves.

**Short email template:**

> Subject: High school freshman looking for a mentor for a TetR-GFP food-safety project
>
> Dear [Name],
>
> I am a freshman at [school] in Austin. I am designing a non-pathogenic E. coli K-12 sensor that turns green when tetracycline or doxycycline is present in milk, using the standard TetR/tetO system and GFP. I have a written proposal, a plasmid design, and a simple mathematical model. I am looking for a mentor who could help me check whether the design is realistic and possibly let me do a small BSL-1 cell-free or E. coli experiment. I am happy to start with computational work and safety training first. Would you be willing to meet for 20 minutes or point me to the right person?
>
> Thank you,  
> Oliver Bigbee

### Phase D — Prepare and pilot (2–4 weeks, with mentor)

- [ ] Complete safety training and get written approval.
- [ ] Choose a plasmid: use an existing TetR-GFP reporter plasmid from Addgene/iGEM if possible; do not build everything from scratch.
- [ ] Order doxycycline/tetracycline standards and a cell-free kit (if using cell-free).
- [ ] Practice pipetting, sterile technique, and fluorescence measurement.
- [ ] Run a pilot: buffer only, no drug vs known drug.
- [ ] Fix problems before running the full experiment.

### Phase E — Experiments (4–8 weeks, with mentor)

- [ ] Cell-free assay first (if available).
- [ ] Then E. coli K-12 transformation and selection (only with mentor approval).
- [ ] Test buffer first, then diluted milk.
- [ ] Run at least 3 replicates per condition.
- [ ] Include all controls.
- [ ] Photograph plates/cells and save raw data.
- [ ] Keep a dated lab notebook.

### Phase F — Analyze, write, and publish (4–6 weeks)

- [ ] Make figures: dose-response curve, time course, controls, milk vs buffer.
- [ ] Do basic statistics and compare with your model.
- [ ] Write the paper in IMRaD order.
- [ ] Get feedback from your mentor and teacher.
- [ ] Present at a school/regional science fair or JSHS.
- [ ] Submit to a high-school journal or competition; only aim for a professional journal if your mentor agrees the data are strong enough.

---

## 6. Realistic timeline

- **Weeks 1–4:** proposal, model, literature review, mentor search.
- **Weeks 4–8:** safety training, ordering, pilot experiments.
- **Weeks 8–16:** main experiments and repeats.
- **Weeks 16–22:** analysis, figures, writing, feedback.
- **Months 6+:** submit, present, revise.

This can stretch longer with school schedules and lab availability. That is normal.

---

## 7. Safety rules (non-negotiable)

- Use *E. coli* K-12 (non-pathogenic, BSL-1) only with teacher/mentor approval.
- No clinical samples, no pathogens, no toxins, no self-experimentation.
- Use grocery-store milk; do not test raw milk from unknown sources.
- Wear gloves and lab coat; bleach bacterial waste; dispose of antibiotics as chemical waste.
- Get written approval before any wet-lab work.

---

## 8. What to do tonight

1. Read this document and mark the parts that feel unclear.
2. Fill in the one-page question/hypothesis in `docs/food-safety-mvp.md`.
3. Make a list of 10 papers/parts you need to read (TetR, tetO, GFP, tetracycline in milk).
4. Draft the mentor email and send it to your biology teacher.
5. Do **not** wait for a lab to start: the proposal, literature review, and model are real research work you can do now.


---

## 9. Who is who in academic research

- **PI (principal investigator):** the professor who runs the lab, gets funding, and is responsible for the lab.
- **Postdoc:** a researcher with a PhD doing advanced lab work.
- **Graduate student:** a PhD student learning research by running a project.
- **Research technician:** paid lab staff who keep experiments and equipment running.
- **Undergraduate / high-school researcher:** a trainee working under a mentor; that is you.
- **Mentor:** the person who trains you, checks your safety, and helps you interpret results.
- **Lab meeting:** weekly group meeting where people show data and get criticized/helped.
- **Journal club:** group discussion of a published paper.
- **Core facility:** shared equipment/services (sequencing, microscopy, plate readers).
- **Funding/grant:** money from a university, government agency, or foundation that pays for supplies and salaries.
- **MTA (material transfer agreement):** paperwork for receiving a plasmid or cell line from another lab/Addgene.

The lab is a team. You do not have to know everything; you ask for protocols, help, and feedback. Criticism of your data is normal and is how the work improves.

---

## 10. How to write a research paper, step by step

1. **Write your one-sentence claim first.** Example: “A low-cost phone/PCB reader detects doxycycline in 1:10 milk using a TetR-GFP E. coli sensor with an LOD of X µg/L.” If you cannot state the claim in one sentence, the paper is not focused yet.
2. **Make the figures first.** Decide which graphs/photos prove the claim: circuit diagram, dose-response, time course, controls, milk comparison, phone vs plate reader. Good figures make the paper.
3. **Write Methods from your lab notebook.** Past tense, enough detail that someone else could repeat it: strains, plasmids, media, antibiotic concentrations, growth conditions, induction protocol, instrument settings, replicates, statistics.
4. **Write Results around the figures.** State what the data show, not what you hoped. Include controls, error bars, and sample size. Do not hide failed or messy data.
5. **Write the Introduction last-ish.** Funnel: broad importance → what is known → what is missing → your question/hypothesis.
6. **Write the Discussion.** Answer the question, compare with prior work, explain limitations (milk matrix, high-copy leak, sample size, instrument), and propose next experiments.
7. **Write Abstract and title last.** The abstract is a miniature paper: question, methods, key result, conclusion.
8. **References and citations.** Cite primary sources; never plagiarize; use a reference manager or consistent style.
9. **Get feedback.** Give it to your mentor and teacher; revise for clarity and honesty.
10. **Submit.** Write a short cover letter; follow the journal/fair formatting rules. For peer review, respond to every comment politely and specifically, even if you disagree.

A paper is not a diary and not a marketing pitch. It is a clear argument supported by evidence, with limitations stated honestly.

---

## 11. How peer review and publishing work

1. You submit to a journal or conference.
2. An editor decides whether to send it out.
3. 2–3 reviewers criticize the work: is the question important, are controls adequate, do the data support the claim, is it reproducible?
4. You get a decision: reject, revise and resubmit, or accept.
5. You revise and respond point by point.
6. If accepted, it is published; if rejected, you can submit elsewhere (after improving it).

**Rejection is normal.** Even good papers get rejected. Preprints (public drafts) and conferences/posters are legitimate steps before a journal paper. For a high-school student, realistic first venues are school/regional science fairs, JSHS, iGEM, high-school journals such as the Journal of Emerging Investigators, or a preprint/co-authored paper with a mentor's lab. A professional journal needs strong novelty, solid data, and a mentor.

**Authorship:** people who do the work, analyze it, and write it are authors. A mentor who supervises may be a senior author. Do not add people who did not contribute. Ask your mentor about authorship expectations early.
