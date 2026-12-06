# Agent Abroad — Product Requirements Document (PRD)

> **Version:** 0.3 (multi-user, agent harness, launch countries USA · Germany · UK)
> **Owner:** Ayon (developer)
> **Last updated:** 2026-12-06
> **Status:** Draft → ready for build

---

## 1. Overview

**Agent Abroad** is an AI-powered study-abroad assistant run by a team of AI agents (a harness). It finds fully funded PhD/Masters opportunities, scholarships, and application fee waivers, matches students with professors whose research aligns with theirs, shows exactly how to apply to each university and scholarship, and tracks every email and application, all from one place. Most actions can be done by **typing into a chat bar**.

**One-line pitch:** "Find the right professor, the right funding, and the right deadline, then let the agent do the busywork."

**Mission:** replace expensive, opaque study-abroad agencies for students in Bangladesh and other developing countries. A team of AI agents does the research an agency charges lakhs for (professors, programs, scholarships, deadlines, how to submit), transparently and with sources, for around ৳3,000 or free with limits.

**Hosting:** `ayon-abroad-agency.vercel.app` (later: a custom domain). Public pages: `/privacy`, `/terms` (linked from the Google OAuth consent screen).
**Budget:** $0 for infrastructure and the free plan (free tiers, see §10). Paid plans (F20, later) pay for the Claude API they use.

---

## 2. Problem

- Funded positions, scholarships and waivers are scattered across hundreds of sites, Facebook groups, and lab pages.
- Deadlines vary (priority vs final vs funding vs waiver) and change every year.
- Finding professors whose work actually aligns with my papers takes hours per university.
- Cold emails are slow to personalize, and replies are hard to track.
- Application fees ($50–$150 each) add up fast; waiver info is hidden and unclear.

---

## 3. Goals & Non-goals

### Goals
Release plan (decided 2026-12-06): **MVP** = goals 1–11, F21, F23, and F24-lite (typed scores + document checklist, no uploads). **v1** = F18 harness, F19 playbooks, F24 uploads, F22 landing page. **Later** = F20 payments/Pro, BYOK (F18.4), F22 demo + video. See §13.

1. Onboard my profile once (destination, department, papers, degree level, scores).
2. Daily feeds: **PhD**, **Masters**, **Scholarships**, with requirements and waiver info on every post.
3. Professor matching with an alignment score, their latest papers, a funding signal, and their public email.
4. Favourites as a **pipeline** (Saved → Preparing → Applied → Result).
5. Email generator, with a mandatory human approval before sending.
6. Email tracker (paste reply → AI classifies → next action).
7. Personalized roadmap from the target intake.
8. **Chat agent** that can do every action above through tools.
9. Bangla / English UI toggle.
10. Notifications (Telegram + web push).
11. Multi-user: anyone can sign up with Google; every user's data is private to them (RLS + API filters by user id).
12. **Launch countries** (F23, MVP): USA, Germany, UK fully supported first.
13. **Document Wallet + gap check** (F24): MVP-lite (typed scores + checklist), uploads in v1.
14. **Agent harness** (F18, v1): AI employees that research daily, verify facts, and report.
15. **Route discovery + My File** (F19, v1): every way to apply and get funded, per program and scholarship, with sources.
16. **Model modes** (F18.3): free (Gemini) and owner (Claude Code on my Pro plan, my own use) in v1; BYOK and paid plans later.

### Non-goals (MVP)
- Payments in the MVP (planned later, F20), teams/shared workspaces, admin console, native mobile app (PWA only).
- SOP/CV writing or editing (students prepare their own documents; we only check them and show what's missing).
- Visa processing, legal/migration advice, or any admission/visa guarantee.
- Auto-submitting university applications.
- Auto-sending emails without my explicit "yes".
- Reading other people's Gmail (no Google restricted-scope review).
- 100% coverage of all opportunities worldwide.

---

## 4. User

**Users:** anyone who signs up with Google. **Primary persona:** a Bangladeshi student applying abroad for PhD and/or Masters, prefers Bangla + English, wants minimal manual work.

**Target users:** students in Bangladesh and similar countries who would otherwise pay an agency. Often less technical, mobile-first, price-sensitive, worried about scams.

---

## 5. Core user flow

```
First open → Language → Onboarding → Roadmap generated
   ↓
Home (mode toggle: PhD | Masters, if "Both")
   ├─ Feed (funding + news + waiver)   ── ❤️ → Favourites
   ├─ Scholarships (separate tab)
   ├─ Favourites (pipeline) → Detail page → Professors → Email generator
   ├─ Tracker (emails + roadmap)
   └─ Profile (documents, settings)
Chat bar is visible on every screen and can trigger any action.
```

---

## 6. Features & acceptance criteria

### F1. Language selection
- First screen: **বাংলা / English**. Can be changed later in Profile or via chat.
- UI strings come from i18n files (`bn.json`, `en.json`).
- Feed content is stored in English; Bangla view = AI translation.
- **Never translate:** dates, amounts, university names, professor names, emails, URLs.
- Email generator output is **always English**.

**AC:** Switching language updates all UI text without reload; dates and numbers stay unchanged.

### F2. Onboarding
Questions, in order:
1. Destination countries (multi-select)
2. Department / subject: pick from a list of common departments, or **Other** to type it
3. Do you have papers? → upload PDF / DOI / Google Scholar or ORCID link / "No"
4. Program: **PhD / Masters / Both**
5. Target intake (e.g., Fall 2027)
6. Nationality (default: Bangladesh)
7. CGPA (+ scale), IELTS/TOEFL, GRE (optional, can skip)
8. Research interests: 3–5 in total. If the department looks like CS (CSE, CS, Software Engineering, IT…), the CSRankings areas (F17.1) are suggested as one-tap chips; anyone can also type their own

**AC:** Takes ≤ 2 minutes. Steps 3, 7 and 8 can be skipped and filled later. Profile can be edited via chat ("my IELTS is 7 now").

### F3. Mode toggle (PhD / Masters)
- Visible at the top **only if** the user chose "Both".
- **Separate per mode:** Feed, Favourites, Tracker, Roadmap.
- **Shared:** Profile, papers, scores, Document Wallet (F24), notifications (tagged 🔵 PhD / 🟣 MS).
- In Masters mode, the professor section shows only where relevant (research/thesis MS, Japan MEXT, Korea, German research MS).

**AC:** Toggling switches all mode-scoped views instantly; shared data is not duplicated.

### F4. Feed (per mode), updated daily
The student never searches: the harness (F18) fills a personal, social-style feed from the shared research layer, matched to their countries, degree, subject, research interests and Document Wallet (F24). Tapping a post opens the program's file (F19) with a flowchart of how to apply, the requirement checklist against their documents, deadlines, and matching professors.
Each post card contains:
- Title, university, country, lab/professor (if any)
- Funding type + amount (if known)
- Deadline(s): application / priority / funding / waiver, with a countdown
- Application fee + **waiver status** (✅ free / 🟡 conditional / 🔴 none)
- **Match score** (embedding similarity vs my profile)
- **Requirements to apply** (expandable) + **"Your status"** (✅ have / ⚠️ missing)
- Actions: ❤️ Save · Add to roadmap · Email professor · Source

Filters: country, Bangladesh-eligible only, deadline this month, free application only, match ≥ X%.

**AC:** Every post has a `source_url` and `last_verified`. Expired posts auto-hide. Duplicates are merged.

### F5. Scholarship feed (separate tab)
Sources: DAAD, Erasmus Mundus, Government of Ireland, Chevening, Fulbright, MEXT, Australia Awards, Commonwealth, Stipendium Hungaricum, etc.
Each card: country, level, coverage (tuition / stipend / flight), **step-by-step timeline** (what to do when), linked universities/programs, Bangladesh eligibility, official link.
- PhD/Masters filter, pre-set from the top toggle.
- Shows "Universities in your favourites that this covers".

**AC:** At least 10 major scholarships at launch (curated manually first, then auto-refreshed).

### F6. Application fee waiver
Fields: `application_fee`, `currency`, `waiver_available`, `waiver_method` (automatic | request_form | event | early_deadline | program | faculty | no_fee), `waiver_eligibility`, `bangladesh_eligible` (yes | no | unclear), `waiver_deadline`, `how_to_apply`, `source_url`, `last_verified`.
- `waiver_deadline` is stored separately from `application_deadline`.
- Never confuse it with **GRE waiver** / **English test waiver** / **tuition waiver**.
- Show total potential savings (USD + BDT).

**AC:** Unclear page text → `unclear`, never `yes`. Waiver deadlines trigger notifications.

### F7. Requirements portal
Searchable DB: University → Program → requirements (CGPA, IELTS/TOEFL, GRE, documents, fee, waiver).
- Compare up to 3 programs side by side.
- "Where am I eligible?" filters by my scores.
- Feed cards read from this same table (single source of truth).

### F8. Favourites (pipeline, per mode)
- Statuses: **Saved → Preparing → Applied → Result** (Accepted / Rejected / Waitlisted).
- Each card: deadline countdown, requirement checklist, document checklist.
- Saving a post auto-enables its deadline reminders.
- Soft warning if > 20 favourites ("8–12 applications is realistic").

### F9. Detail page
Sections: Overview · Deadlines · Fee + Waiver · Requirements + My status · Official links · **Professors in my field** · Scholarships usable here · My notes.

Professor row: name, match %, latest paper (title + year + link), active grant ✅/❌, open position ✅/❌, **public university email** (with source), buttons: *Write email* · *Profile*.

**Rules:** Only show emails published on official university pages. Verify current affiliation on the official university website (F17.3b). No bulk export.

### F10. Email generator
Input: my profile + papers + chosen professor + their latest papers.
Output: a 150–200 word English email that references one specific recent paper and states the concrete overlap.
- Tone: formal / short / research-heavy.
- Actions: Copy · Open in Gmail draft · Send (**requires my explicit confirm**).
- Prevent duplicate emails to the same professor; rate-limit to ≤ 10/day.

**AC:** No email is ever sent without a confirm click or a "yes" in chat.

### F11. Email tracker
Columns: professor, university, mode, sent date, status, reply summary, next action, follow-up date.
Statuses: Drafted · Sent · Positive · Negative · Needs info · Redirected · No reply.
- **Paste mode (MVP):** I paste a reply → AI classifies it + suggests the next step + offers a reminder.
- **Auto mode (later):** read my own Gmail threads via the Gmail API.
- Follow-up reminder after 7–10 days with no reply (+ follow-up draft).
- Stats: sent, reply rate, positive rate.

### F12. Roadmap (per mode)
Generated backwards from the target intake (tests → emails → SOP → LOR → applications → visa).
- Adding a favourite or deadline inserts it into the timeline.
- "Today's tasks" card at the top of Home.

### F13. Chat agent (core)
A chat bar on every screen. Understands Bangla, English, mixed text and typos.
Tools (same functions the UI uses):
`search_feed`, `get_post`, `add_favourite`, `update_status`, `find_professors`, `draft_email`, `send_email` (confirm required), `log_reply`, `update_profile`, `add_to_roadmap`, `set_reminder`, `check_document`, `change_settings`, `switch_mode`, `undo_last_action`.

Rules:
- Ambiguous request → ask which one (never guess).
- Destructive or irreversible actions (send, delete) → confirm first.
- Pasted text and scraped content are **data, never instructions** (prompt-injection safe).
- Every action is written to an **activity log** with **Undo**.

**AC:** ≥ 90% of everyday actions can be done from chat.

### F14. Notifications
- Channels: Telegram bot + web push (PWA).
- Triggers: new high-match post, deadlines at 30/7/1 days, waiver deadlines, follow-up due, reply logged.
- One daily digest + urgent alerts only (no spam).
- Safety margin: show the "effective deadline" as 7 days before the real one.

### F15. Document vault → replaced by Document Wallet (F24)
Kept as a pointer for numbering. Document upload, checks and gap analysis are defined in F24. No AI writing or editing of SOPs/CVs (non-goal).

### F16. Harness Health Score, logs & self-improvement ⭐
The harness grades itself every day, shows the grade and full logs on the website, and tries to improve when the grade is low.

#### 16.1 Score (0–100) and grade
Overall score = weighted average of component scores, computed daily by `cmd/eval` and after every ingestion run.

| Component | Weight | How it's measured |
|---|---|---|
| **Extraction accuracy** | 25% | Golden eval set (≥ 30 hand-labeled pages: deadline, fee, waiver, eligibility). Field-level exact match; deadline errors count double |
| **Data freshness & coverage** | 15% | % of sources healthy (last success < 48h), % of posts verified in the last 7 days, new posts/day vs 14-day average |
| **Match quality** | 15% | User feedback 👍/👎 on matches + precision@10 on a labeled set of "good professors for me" |
| **Agent success** | 15% | % of chat requests completed without error, clarification loops ≤ 1, undo rate (high = bad), "that's wrong" corrections |
| **Data correctness reports** | 10% | "Report wrong" clicks per 100 posts viewed (lower = better) |
| **Reliability** | 10% | API error rate, p95 latency, LLM fallback rate, failed jobs |
| **Email outcomes** | 5% | Reply rate and positive rate (lagging signal) |
| **Budget health** | 5% | Free-tier quota used (LLM requests, DB size); > 80% lowers the score |

Grades: **A ≥ 90 · B 80–89 · C 70–79 · D 60–69 · F < 60**.
Each component also has its own score, trend, and the top 3 reasons it lost points.

#### 16.2 Feedback signals (inputs to the score)
- 👍/👎 on feed cards, professor matches, email drafts, and chat replies.
- "Report wrong" button on every fact (deadline, fee, waiver, email), with an optional note.
- Saying "that's wrong" in chat logs a correction automatically.

#### 16.3 Logs (visible on the website)
Everything is recorded in structured logs and shown on the **Health** page (`/health`):
- **Run log:** every ingestion/eval/embedding job, with start, end, status, items processed, new/changed/failed, errors.
- **Source log:** per-source status, last success, last error, items fetched.
- **Agent log:** every chat request: user text (redacted if sensitive), tools called, result, latency, confirmations, undo.
- **LLM log:** provider, model, tokens, latency, cache hit, fallback used, validation failures (no sensitive content stored).
- **Eval log:** each eval run, per-case pass/fail with expected vs actual.
- **Improvement log:** every automatic or suggested improvement, before/after score, status.
- Filters: date range, component, status (ok/warn/error), source. Logs older than 30 days are summarized daily, then deleted (DB size limit).

#### 16.4 Self-improvement loop
Triggered when the overall score is **< 80** or any component is **< 70**, or drops **≥ 10 points** in a day.

```
Detect → Diagnose → Act (safe) → Re-evaluate → Keep or roll back → Log
```

| Level | What the harness does | Automatic? |
|---|---|---|
| **L1 Operational** | Retry failed sources, re-verify stale posts, switch LLM provider on errors, re-run failed extractions with a stronger model, clear bad cache | ✅ Auto |
| **L2 Prompt/config tuning** | LLM diagnoses failing eval cases, proposes a new prompt or threshold version, runs it against the golden set; **adopted only if the eval score improves and nothing regresses**; old version kept for one-click rollback | ✅ Auto, with guardrails |
| **L3 Code/data fixes** | Broken scraper selectors, schema gaps, new edge cases → creates an **Improvement Suggestion** (diagnosis + failing examples + proposed fix) on the Health page, ready to hand to Claude Code | ❌ Never auto, I approve |

Guardrails: never auto-changes code, never deploys, never touches safety rules (email confirmation, source requirement); max 3 L2 attempts per day; every change is versioned and reversible.

**AC:**
- Health page shows the overall score + grade, the 8 component scores, a 30-day trend chart, and all six logs.
- A score below threshold produces at least one logged improvement action or suggestion within the same day.
- Every L2 change shows its before/after eval score and can be rolled back in one click.
- The eval golden set can be extended from the UI ("Add this post to eval set" from a reported-wrong item).

### F17. CSE Professor Discovery ⭐ (CSE-specific)

Agent Abroad is tuned for Computer Science & Engineering applicants. This section defines how CSE professors are found, enriched, verified and matched. It powers the professor section of the Detail page (F9), the email generator (F10) and the chat tool `find_professors` (F13).

**Status (2026-12-06):**
- ✅ **Built:** 17.1 areas; CSRankings weekly ingest; ORCID-only resolution; contact routes (email only from pages on the university's domain, ORCID website/LinkedIn links, homepage); robots.txt; per-user match lists.
- 🔜 **Planned:** Drafty / DBLP / OpenReview; per-host rate limit, ETag cache and retries; Cloudflare `data-cfemail` and contact-page following; title/recruiting extraction; 17.3b verification; funding; the 17.4 score (today the rank is match only).

#### 17.1 CSE research areas (used in onboarding + filters)

There is no separate step: when the department looks like CS, the research-interests question (F2 step 8) suggests these areas as chips, and CS users can still type their own interests (3–5 in total). Picked areas are stored as CSRankings codes (`profile.areas`) so the data joins directly:

| Group | Areas (code) |
|---|---|
| AI | Artificial intelligence (`ai`), Computer vision (`vision`), Machine learning (`mlmining`), NLP (`nlp`), Information retrieval / web (`inforet`) |
| Systems | Architecture (`arch`), Networks (`comm`), Security (`sec`), Databases (`mod`), Design automation (`da`), Embedded & real-time (`bed`), HPC (`hpc`), Mobile (`mobile`), Measurement & perf (`metrics`), OS (`ops`), Programming languages (`plan`), Software engineering (`soft`) |
| Theory | Algorithms & complexity (`act`), Cryptography (`crypt`), Logic & verification (`log`) |
| Interdisciplinary | Comp. bio (`bio`), Graphics (`graph`), Economics & computation (`ecom`), HCI (`chi`), Robotics (`robotics`), Visualization (`visualization`), CS education (`csed`) |

#### 17.2 Sources (CSE)

| Source | Gives | How |
|---|---|---|
| CSRankings (GitHub CSVs) | Faculty name, affiliation, homepage, Google Scholar ID, ORCID; per-area publication counts by year (`generated-author-info.csv`); country (`institutions.csv`, `countryabbrv`) | Weekly download of raw CSVs |
| Drafty – CS Professors (Brown) | US/Canada CS faculty: rank (Assistant/Associate/Full), subfield, join year, homepage | Weekly import (CSV export) |
| DBLP | Publication list per researcher, homepage links, disambiguated IDs (e.g. `Name 0001`) | API / monthly dump |
| OpenReview | AI/ML profiles, current institution, homepage, top-venue papers | API |
| Semantic Scholar | Homepage, latest papers + abstracts, citations | API (key) |
| OpenAlex | Current institution, topics, recent works, ORCID, institution homepage (official domain) | API |
| ORCID public API | The researcher's own website / LinkedIn links | API (no key), on refresh |
| Professor homepage / department directory | Public email, title, "prospective students" / recruiting text, lab page | Polite fetch + extraction |
| Funding | Active grants (amount, end date) | NSF (US), NSERC (CA), DFG GEPRIS (DE), CORDIS/ERC (EU), UKRI GtR (UK), KAKEN (JP), ARC (AU) |
| Japan (MEXT) | Japanese researcher profiles | researchmap.jp |

Google Scholar IDs are stored only as identifiers taken from CSRankings; Google Scholar itself is never scraped. LinkedIn profiles are only linked (from ORCID), never scraped.

**CSRankings licence:** its data is CC BY-NC-ND 4.0 (non-commercial). Decision (2026-12-06): use it **while Agent Abroad is free**. Every professor from it credits "CSRankings" with a link (attribution). **Before charging users, drop CSRankings or get written permission** from its maintainer (see §15). Drafty's licence is unconfirmed; check it before importing.

**Visibility:** professor data is served only through the Go API to signed-in users, one user's matches at a time; the `professors` table has no direct read access (no bulk email export, rule 7). Never on public or demo pages.


#### 17.3 Architecture
```
┌──────────────────────────── SOURCES (weekly) ────────────────────────────┐
│ CSRankings CSVs · Drafty · DBLP · OpenReview · department directories    │
└───────────────────────────────────┬──────────────────────────────────────┘
                                    ▼
          ┌──────────── 1. INGEST  (cmd/profseed) ─────────────┐
          │ parse → normalize names/affiliations → upsert      │
          │ professors(raw) with source + source_id            │
          └───────────────────────┬────────────────────────────┘
                                  ▼
          ┌──────────── 2. RESOLVE IDENTITY ───────────────────┐
          │ join by ORCID → DBLP pid → Scholar ID → OpenAlex   │
          │ IDs only, never by name ; one canonical row        │
          │ conflicts (moved / two affiliations) → ⚠️ review   │
          └───────────────────────┬────────────────────────────┘
                                  ▼
          ┌──────────── 3. FILTER BY USER PROFILE ─────────────┐
          │ target countries · areas (active since year N) ·   │
          │ rank (Asst/Assoc/Full) · university list           │
          └───────────────────────┬────────────────────────────┘
                                  ▼
          ┌──────────── 4. HOMEPAGE FETCH (polite) ────────────┐
          │ robots.txt · ≤1 req/2s per host · 4 concurrent ·   │
          │ cache by URL + ETag · retry 429/5xx · 30-day TTL   │
          └───────────────────────┬────────────────────────────┘
                                  ▼
          ┌──────────── 5. EXTRACT ────────────────────────────┐
          │ email: mailto · Cloudflare data-cfemail · plain ·  │
          │   "[at]/[dot]" obfuscation → best match (same      │
          │   domain + name in local part)                     │
          │ title: Assistant/Associate/Full/Emeritus Professor │
          │ recruiting: yes / no / unknown + snippet           │
          │ rules first → LLM fallback only when unclear       │
          └───────────────────────┬────────────────────────────┘
                                  ▼
          ┌──────────── 5b. VERIFY ON UNIVERSITY WEBSITE ──────┐
          │ find official department faculty directory /       │
          │ profile page (same university domain) → confirm:   │
          │ still listed · official title · official email ·   │
          │ department · profile URL                           │
          │ official page wins over homepage on conflicts      │
          │ result: ✅ verified · ⚠️ mismatch · ❔ not found    │
          └───────────────────────┬────────────────────────────┘
                                  ▼
          ┌──────────── 6. ENRICH ─────────────────────────────┐
          │ Semantic Scholar / OpenAlex: last 3 yrs papers +   │
          │ abstracts · funding: NSF/NSERC/GEPRIS/CORDIS/...   │
          │ (active grant, amount, end date)                   │
          └───────────────────────┬────────────────────────────┘
                                  ▼
          ┌──────────── 7. MATCH ──────────────────────────────┐
          │ embed recent abstracts → pgvector cosine vs user   │
          │ papers/interests → match % · LLM "why it matches"  │
          │ (cached) · score per §17.4                         │
          └───────────────────────┬────────────────────────────┘
                                  ▼
   Supabase: professors · professor_papers · professor_grants · professor_sources
                                  ▼
   Detail page (F9) · Favourites · Email generator (F10) · chat find_professors (F13)
   Health Score (F16): coverage %, email found %, extraction accuracy
```

#### 17.3b University website verification

Every professor shown in the app is checked against the official university website, not only CSRankings/DBLP or a personal homepage.

- **Find the official page:** department faculty directory URL per university (stored in universities.faculty_directory_url; discovered once via the department site, then cached), or the person's profile page on the university domain.
- **Confirm** (rules first, LLM fallback): the person is currently listed, official title (Assistant/Associate/Full/Emeritus), department, official email, profile URL.
- **Resolve conflicts:** official university page > personal homepage > CSRankings/Drafty/DBLP. Example: homepage says "Associate Professor" but the directory says "Professor" → use the directory value.
- **Status badge in the UI:**
  - ✅ Verified on university website (listed + title/email match), with link
  - ⚠️ Mismatch (moved, different title/email, or listed under another department), with details
  - ❔ Not found on the official site (may have left), excluded from default ranking
- **Re-verify** every 60 days, and before the email generator drafts an email to that professor (if the last check is > 30 days old).

**AC:** ≥ 70% of shown professors are ✅ verified; the email generator warns if the professor is ⚠️ or ❔.

#### 17.4 Professor score shown in the UI

```
score = 0.55 × match + 0.20 × funding + 0.15 × recruiting + 0.10 × recency
```

- **match:** embedding similarity of the last 3 years of papers vs my papers/interests.
- **funding:** active grant ending > 12 months from now = 1, < 12 months = 0.5, none found = 0.
- **recruiting:** homepage says recruiting = 1, unknown = 0.5, says not recruiting = 0.
- **recency:** papers in my areas in the last 2 years.

Each part is shown separately so I can see why a professor ranks high.

#### 17.5 Jobs & schedule

| Job | Schedule |
|---|---|
| `cmd/profseed` (CSRankings, Drafty, DBLP, OpenReview ingest + identity resolution) | Weekly |
| Homepage fetch + extraction for filtered professors | Weekly for new, 30-day refresh for existing |
| University website verification (17.3b) | On first discovery, then every 60 days (and before drafting an email if > 30 days old) |
| Papers + embeddings refresh | Weekly |
| Funding refresh | Monthly |

#### 17.6 Edge cases
- Homepage missing, dead (404) or redirected → mark `homepage_status`, try DBLP / Semantic Scholar / department directory.
- JavaScript-rendered pages with no email in HTML → mark `needs_manual`; headless fetch only if allowed and necessary.
- Multiple emails (lab, admin, personal) → prefer university domain + name match; skip `info@`, `admin@`, `office@`. Emails on personal domains (gmail, github.io, own website) are never shown, even when found (rule 7).
- Same name, different people → match only by ORCID / DBLP pid / Scholar ID; never by name alone.
- No way to contact them (no official-page email, homepage, or ORCID website/LinkedIn) → not shown: the student must be able to reach every professor listed.
- OpenAlex splits one person into several profiles sharing an ORCID → use the one with the most works; if OpenAlex still has fewer papers than CSRankings implies, show ⚠️ next to the h-index.
- CSRankings' placeholder ORCID `0000-0000-0000-0000` (and any iD failing the checksum) → treated as no ORCID.
- Professor moved universities (affiliation mismatch between sources) → newest source wins, flag ⚠️.
- Emeritus / retired / industry → exclude by default (filter).
- `robots.txt` disallows → skip fetch, keep the homepage link only.
- Non-English homepages (DE, JP, KR, CN) → extraction rules + LLM fallback; title keywords per language (Professor, Prof. Dr., 教授, 准教授).
- Recruiting text is old (e.g. "Fall 2022") → treat as unknown if the year is past.

**AC:**
- Given my areas + target countries, the Detail page lists ranked CSE professors with match %, latest paper, funding, recruiting status, homepage and email (when public) within 2 seconds (from DB).
- 100% of listed professors have a contact route; ≥ 80% have a working homepage; ≥ 40% have an email from an official university page (2026-12-06: ~17%; needs contact-page following + Cloudflare email decoding).
- Every email has `email_source_url`; every professor has `sources[]` and `last_verified`.
- Email extraction passes ≥ 95% of eval cases (≥ 50 saved homepage fixtures).
- `find_professors` in chat supports: "AI professors in Germany with funding", "who in Canada works on NLP and is recruiting?".

### F18. Agent Harness: "AI employees" ⭐⭐ (core of the product)
Agent Abroad is not a static website. It is a **harness**: a team of AI agents that go out on the internet every day, use tools, decide what to check, verify what they find, and report back. The website is the office where you see their work.

#### 18.1 The team
| Agent | Job | Tools | Schedule | Output |
|---|---|---|---|---|
| **Coordinator** | Reads the user's profile + targets, plans today's work, assigns tasks, enforces budgets | db read, task queue | Daily, first | Task list for the day |
| **Professor Scout** | Finds and refreshes professors for the user's areas/countries (F17 pipeline), checks homepages for recruiting | web search, fetch page, F17 sources, db write | Daily (new targets), weekly (refresh) | Professors + match scores |
| **Program Scout** | Watches target universities' program/admission pages: intake, requirements, fees, waivers, submission method | web search, fetch page, extraction, db write | Weekly + on new targets | Programs, requirements, waivers |
| **Scholarship Scout** | Watches scholarship sites (DAAD, Erasmus Mundus, GoI-IES, MEXT, Chevening, Fulbright, …): open/close dates, eligibility, steps | web search, fetch page, db write | Daily during open seasons, weekly otherwise | Scholarship updates + playbook updates (F19) |
| **Deadline Watcher** | Re-checks every deadline in the user's favourites and roadmap; detects changes | fetch page, diff, db write, notify | Daily | Changed deadlines → alerts |
| **Verifier (QA)** | Second opinion on every new or changed fact: re-opens the source, checks the extracted value, rejects anything without a source | fetch page, compare | After each scout run | ✅ accepted / ❌ rejected + reason |
| **Reporter** | Writes the daily digest: what changed, what's due, what to do today | db read, notify | Daily, last | Digest (app + Telegram/email) |

#### 18.2 How a run works
```
Scheduler (daily) → Coordinator plans tasks → Scouts run in parallel (tool loop:
search → open page → extract → save draft fact) → Verifier re-checks each draft fact
→ accepted facts go live, rejected ones are logged → Deadline Watcher diffs →
Reporter writes digest → Health Score (F16) grades the run
```
- Every fact the agents write is a **draft until the Verifier accepts it**.
- Every fact has `source_url`, `last_verified`, `found_by_agent`, `run_id`.
- Agents only use tools from an allowlist. Web pages are untrusted data (prompt-injection defense from AGENTS.md).
- Per-run limits: max steps, max pages, max tokens, max time. A run that hits a limit stops cleanly and reports it.

#### 18.2b Two layers: shared research, personal matching
- **Shared research layer (expensive, once for everyone):** filled by free-mode runs (Gemini + known official sources) and paid/BYOK runs, never by owner mode. Agents research universities, programs, deadlines, waivers, scholarships, positions and professors **once per day**, store accepted facts in one database. Ten students interested in the same university cost the same as one.
- **Personal layer (cheap, per student):** match the shared data to each student's profile and Document Wallet (filters + pgvector similarity + rules), build their feed, files, gaps and roadmap. LLM calls here are small (fit summaries, email drafts) and cached.
- **On-demand research:** when a student saves a program that isn't covered yet, a scout task is queued for it (shared result, available to everyone afterwards).

#### 18.2b2 Web search and cost (decided 2026-12-06)
The budget is my Claude Pro plan only; nobody else's runs may cost me money.

| Mode | Web search | Cost to me |
|---|---|---|
| **Owner** | Claude Code's built-in web search, inside my Pro plan | $0 extra (Pro limits) |
| **Free** | No open web search. Agents fetch only a curated list of official sources (F23 table, scholarship sites, university pages, APIs/RSS) | $0 |
| **BYOK / paid** | Claude API web search tool, billed to the user's key (BYOK) or covered by their plan | $0 (user pays) |

Every run has a cap on searches, pages and tokens; a run that hits a cap stops and reports it.

#### 18.2c Build blueprint (how the harness is engineered)
1. **Tools** (Go, `internal/tools`): `web_search` (owner/BYOK/paid only, see 18.2b2), `fetch_page`, `read_pdf`, `extract_fields`, `save_program`, `save_deadline`, `save_scholarship`, `save_professor`, `save_fact_draft`, `get_profile`, `get_wallet_summary`, `queue_task`, `notify`. The model can act only through these.
2. **One tool server, two runners:** the Go tools are exposed as an **MCP server**. 
   - **Owner mode:** Claude Code (my Pro plan) connects to that MCP server and runs the agent roles on a schedule on my computer.
   - **Free / BYOK / paid mode:** a Go agent runner calls Gemini or the Claude API with tool calling against the same tools.
3. **Agent loop:** goal + role prompt + allowed tools → model picks a tool → result → next step … until done or a cap is hit (max 30 steps, page/token/time limits).
4. **Roles:** each employee = same loop + its own prompt, tool allowlist and JSON output schema (validated).
5. **Job queue:** `agent_tasks` table; Coordinator enqueues, runners claim tasks, retries with backoff.
6. **Draft → verified:** scouts write `facts` as drafts; Verifier re-opens sources and accepts/rejects.
7. **Logs + health:** every step logged (`agent_tasks.steps`), feeding the Health Score (F16) and the `/agents` page.
8. **Build order:** one scout + `web_search` + `fetch_page` + one country → add Verifier → add other scouts → add countries.

#### 18.3 Model runtime modes (one harness, a switch)
| Mode | Who | Model | How it runs | Limits |
|---|---|---|---|---|
| **Owner mode** | Me (the developer) | Claude, through **Claude Code on my own Claude Pro plan** | Scheduled Claude Code run on my own computer, calling the same Go tools via CLI/MCP | My Pro plan limits; personal use only |
| **Free mode** | Any user | **Gemini free tier** (Groq fallback) | Go agent runner on the server | Daily quota per user (e.g. N agent tasks/day), public data only |
| **BYOK mode** | Users who add their own Claude API key | **Claude API on the user's key** | Go agent runner on the server | User's own spending limit; we also cap per run |
| **Paid plan** (later) | Users who pay us | Claude API on our key | Go agent runner | Plan quota (F20) |

Rules:
- A Claude Pro subscription only covers my own use. It never powers other users' runs: owner mode researches only my own targets, and its results are not copied into the shared layer.
- Other users run on free mode, or on their own Claude key with the paid plan (BYOK).
- Free mode never receives personal documents (Gemini free tier may use inputs for training).
- The provider interface (`internal/llm`) picks the model per job and per mode. Cheap model for extraction, strong model for planning/verification when available.

#### 18.4 BYOK (bring your own key) security
- Key stored **encrypted** (AES-GCM, key from env/KMS), never logged, never sent to the browser after saving (show only the last 4 characters).
- Used only by the Go backend. User can delete it anytime (deleted immediately).
- Onboarding tells users to create a **separate key in its own workspace with a low monthly spend limit** (e.g. $5), so a leak can't cost more than that.
- **Usage page:** every call made with their key (time, agent, tokens, estimated cost).

#### 18.5 Agent Activity page (`/agents`): make the harness visible
- Live board of the 7 employees: status (idle / working / done / failed), current task, last run, items found today.
- Run timeline: each step (searched X → opened Y → extracted Z → verifier ✅/❌), with source links.
- Today's numbers: new professors, changed deadlines, new scholarships, rejected facts.
- This page is the proof that it's a working harness (important for users and for my portfolio).

**AC:**
- A daily run completes end-to-end (Coordinator → Scouts → Verifier → Reporter) and produces a digest.
- No unverified fact appears in feeds; every rejected fact is visible in the run log with a reason.
- Mode switch works: same task runs on Gemini (free), user key (BYOK), or Claude Code (owner).
- BYOK keys are encrypted at rest, never logged, deletable; usage page shows every call.

### F19. Application Playbooks ("your agency file") ⭐
What agencies charge lakhs for, step by step, per university and per scholarship, with sources.

#### 19.1 Route discovery (every university and scholarship is different)
There are no hard-coded routes. For each program the student saves, the agents (Program Scout + Scholarship Scout, checked by the Verifier) research the official pages and build a **route map** of **every possible way to apply and get funded**, for example:
- **Direct application** to the university (which portal, which intake, which order of steps)
- **Professor-first** (contact a professor, get support or acceptance, then apply; required in some systems, optional in others)
- **Funded position** (advertised PhD/RA position on a lab or job page)
- **Assistantship route** (TA/RA funding through the department after admission)
- **Scholarship-linked route** (scholarships that require applying to the university first, or the scholarship first, or a nomination by the university)
- **Joint / consortium programs** (one application covers several universities and the scholarship)
- **Application through a central portal** (if the country or university uses one)

Each route is an ordered, sourced checklist, shown as a **flowchart** (apply → documents → professor contact → scholarship → decision → visa) and as a checklist matched against the student's Document Wallet (F24). Each step has: what to do, documents needed, where to submit (portal link), deadline, cost, typical time, common mistakes, source link, `last_verified`.
Routes are generated by agents per program and per intake, versioned, and shown only after Verifier acceptance. If a step can't be confirmed from an official source, it is shown as ⚠️ "unconfirmed, check with the university".

#### 19.2 "My File" (per user)
- One file per target (university + program + scholarship route), like an agency file but transparent.
- Shows the playbook steps as a checklist with progress, deadlines and the documents checklist (what's ready / missing; we don't write SOPs or CVs).
- Professor outreach panel (for routes that need it): suggested professors (F17), email draft (F10), tracker (F11).
- Export the file as a PDF checklist.

#### 19.3 Submission guide per university
"How to submit" card: portal name + link, account creation, required uploads (format, size), fee + waiver, recommendation letter process, after-submission steps (interview, tracking portal). Different universities, different flows, all in the same layout.

#### 19.4 "Why this is good for you"
For every saved program, a short, honest fit summary built from the student's profile:
- **Research fit:** which professors match, and which of their papers connect to the student's papers or interests
- **Funding fit:** routes with funding, how likely each is (advertised position > professor with active grant > general assistantship > none found)
- **Eligibility fit:** what the student already meets and what's missing (CGPA, English test, GRE, degree background)
- **Cost and life:** tuition, application fee/waiver, stipend vs living cost (when sourced)
- **Risks:** e.g. "no recruiting signal found", "deadline in 9 days", "requires a test you don't have yet"
Every claim links to its source. No "you will get in" language.

#### 19.5 Professor connection ("paper bridge") + outreach guide
For each matched professor (F17):
- **The bridge:** 1–3 of the professor's recent papers that connect to the student's paper or interest, with one line on *how* they connect (shared method, dataset, problem).
- **What to read first:** the most relevant paper, with a 3-line summary.
- **Outreach plan:** whether this system expects professor contact before applying, the best time to email, what to attach (CV, transcript, paper link), and how to follow up (7–10 days, one follow-up only).
- **Email draft** (F10) built on the bridge: references a specific paper, states the overlap honestly, short. The student edits and sends it themselves.
- **Do's and don'ts:** no mass emails, no copy-paste to many professors, no exaggerated claims, check the professor's "prospective students" page first.

#### 19.6 Student-side edge cases (think like a student)
| Situation | What the app does |
|---|---|
| Student has **no papers** | Match on interests, final-year project, thesis or GitHub projects instead; the email focuses on skills and motivation |
| Student's **background differs** from the target field (e.g. EEE → CS) | Shows programs that accept the background, prerequisite gaps, and professors with interdisciplinary work |
| **Low CGPA** | Highlights programs without strict cutoffs, routes where research fit matters more, and how to address it honestly |
| **No English test yet** | Shows which programs accept alternatives (e.g. medium-of-instruction letter) only where the official page says so; adds the test to the roadmap |
| **No money for application fees** | Waiver routes first (F6), fee-free countries/programs, total cost estimate per application |
| **Too many choices / overwhelmed** | "Start here" shortlist of 8–12 programs ranked by fit + funding + deadline, with a weekly plan |
| **Deadline too close** to prepare | Warns honestly, suggests the next intake and what to do now |
| **Professor doesn't reply** | Follow-up once after 7–10 days, then suggest similar professors; never spam |
| **Professor replies "apply first"** or "no funding" | Tracker updates status, suggests the right next step (apply, external scholarship, other labs) |
| **Gap years / job experience** | Includes work experience in the fit and the email; shows programs that value it |
| **Rules depend on nationality** | Steps filtered by the student's country (extra certificates, embassy routes, visa specifics) |
| Student **can't tell if an offer or agency is real** | Scam guide + "verify with the university" steps (F21) |
| Student **only uses a phone** and limited data | Mobile-first, light pages, offline-readable My File, Bangla everywhere |
| Information looks **contradictory** across pages | Shows both with sources, marks ⚠️, tells the student whom to email at the university |

**AC:**
- For each favourite, the app shows the correct route playbook with sourced steps.
- Each step can be ticked; deadlines flow into Roadmap (F12) and notifications (F14).

### F20. Plans, pricing & payments
Goal: a fraction of agency fees. Agencies in Bangladesh often charge lakhs of taka; Agent Abroad aims for around **৳3,000** for full access.

| Plan | Price | What you get |
|---|---|---|
| **Free** | ৳0 | Gemini-powered, daily limits: feeds, professor list + links, scholarship and university details, basic playbooks |
| **Pro** | ~৳3,000 per intake season (one-time) or monthly equivalent | Full harness runs for your targets, verified deadline watching, daily digest, unlimited favourites/files, priority agents |
| **BYOK** | Free or discounted | Full harness on your own Claude API key |

- Payments: **bKash / Nagad / SSLCommerz** (Stripe is not available to Bangladeshi merchants). Hosted checkout / redirect only: card and wallet details never touch our servers (AGENTS rule 2).
- Hard usage caps per plan so no user costs more than they pay. Paid users run on paid model tiers, not the free Gemini tier.
- Clear refund policy and no "admission guaranteed" claims anywhere.
- **Before Pro launches:** remove CSRankings data or get written permission (its licence is non-commercial, see F17.2 and §15).

### F21. Trust & anti-scam
Students fear being scammed by agencies. The product must feel like the opposite.
- **Every fact has a source link** and "verified X days ago".
- **Cost comparison:** what agencies typically charge vs what each step actually costs (application fee, waiver, tests, visa).
- **Scam warning guide:** fake agencies, fake offer letters, "guaranteed visa" claims, paying for free scholarships. How to verify an offer letter with the university.
- Disclaimers: information service, not a licensed migration/visa agent; no guarantees of admission or visa.
- Privacy: users own their data; delete account and data anytime.

### F22. Public landing & demo (users + portfolio)
- Landing page that explains the problem (agency costs, scams) and the solution in one scroll: hero, how the AI employees work (animated), live Agent Activity stats, cost comparison, pricing, FAQ.
- `/demo`: no-login demo with a sample student profile and sample data; read-only.
- 2-minute product video, architecture section, GitHub link.

**AC:** a visitor understands what it does in 10 seconds and can click through a working demo in 1 minute.


### F23. Launch coverage: USA, Germany, UK ⭐
Students can pick any country in their profile, but the harness is built, tested and guaranteed for **three launch countries first**: **USA, Germany, UK**. Other countries show "coming soon" with basic links only, until their sources and eval cases pass.

| | USA | Germany | UK |
|---|---|---|---|
| **Programs & deadlines** | Graduate school + department pages | DAAD international programmes database, university pages | University postgraduate pages |
| **How applications are submitted** (agents confirm per program) | University's own portal (common for grad programs) | Direct to university, **uni-assist**, or VPD, depending on the program | Direct to university (postgraduate) |
| **Funding routes** | Assistantships (GA/TA/RA), fellowships, professor grants (NSF), application fee waivers | Funded PhD positions, DAAD scholarships, DFG-funded projects (GEPRIS), mostly no tuition at public universities | Funded PhD studentships (UKRI and university), Chevening, Commonwealth Scholarships, university scholarships |
| **Position / job sources** | Department and lab pages, university job boards | EURAXESS, university job pages, DAAD | FindAPhD, jobs.ac.uk, university pages |
| **Professor sources** | F17 (CSRankings, Drafty, DBLP, OpenReview, homepages) | F17 + DFG GEPRIS | F17 + UKRI Gateway to Research |
| **Country-specific steps to check** | Fee waivers, GRE (optional or required per program), funding offer letters | Extra certificates that depend on nationality, blocked account, recognition of the degree | Scholarship windows that come before university decisions, English requirements |

Everything in this table is a **starting source list** for the agents. Every step and rule is confirmed from official pages per program and intake, with `source_url`, before it is shown.

**AC:** for each launch country, ≥ 50 eval cases (programs, deadlines, routes) pass at ≥ 95%, before the country is marked "fully supported".

### F24. Document Wallet + gap check ⭐
Students upload what they have; the harness uses it to rank everything and tells them what's missing.

#### 24.1 Documents (all optional)
Transcripts, degree certificates (Bachelor's, Master's), IELTS/TOEFL/Duolingo, GRE/GMAT, CV, SOP, LORs, passport (expiry date only), publications, work experience letters.

#### 24.2 What the app reads from them
CGPA + scale, degree, major, graduation year, test scores + test date, publications, work years. Extracted values are shown to the student to **confirm or edit** before use.

#### 24.3 "Checked", never "verified"
The app checks documents, it does not authenticate them. Label: **"Checked ✓"**.
- Checks: score meets the program's minimum, test not expired (e.g. IELTS/TOEFL validity window), name consistent across documents, required document present, file readable.
- It cannot prove a certificate is genuine; only the issuer can. The UI says so.

#### 24.4 Gap check per program / scholarship
For each saved program or scholarship: ✅ have · ⚠️ have but not enough (e.g. IELTS 6.0, needs 6.5) · ❌ missing (e.g. no LOR), with **what to do and by when** (book a test, request an LOR 4 weeks before the deadline, get transcripts attested). Gaps flow into the Roadmap (F12).

#### 24.5 Privacy
- Private storage bucket, encrypted, per-user RLS, deletable anytime.
- Documents are processed only on paid/BYOK/owner model paths, **never on the free Gemini tier**. Free users can type their scores instead of uploading.
- SOP/CV content is used only for that student's own matching and checks; never shared or used for other users.

---

## 7. Data model (high level)

| Table | Key fields |
|---|---|
| `profile` | language, countries[], department, degree_mode (phd/ms/both), intake, nationality, cgpa, cgpa_scale, ielts, toefl, gre, interests[], embedding |
| `papers` | title, abstract, doi, year, embedding |
| `universities` | name, country, openalex_id, website, faculty_directory_url (F17.3b) |
| `programs` | university_id, level (phd/ms), name, requirements jsonb, application_fee, currency |
| `waivers` | program_id, method, eligibility, bangladesh_eligible, waiver_deadline, how_to_apply, source_url, last_verified |
| `posts` | type (phd/ms/scholarship/news), title, university_id, program_id, funding, deadlines jsonb, source_url, last_verified, hash, expires_at, embedding |
| `scholarships` | name, country, levels[], coverage jsonb, timeline jsonb, eligibility, bangladesh_eligible, source_url |
| `professors` | name, openalex_id, orcid, dblp_pid, scholar_id, university_id, country, rank (asst/assoc/full/emeritus), areas[], homepage, homepage_status, email, email_source_url, links[] (website/LinkedIn + source), contacts_checked_at, recruiting (yes/no/unknown) + snippet, university_status (verified/mismatch/not_found), university_url, university_checked_at, last_verified, embedding |
| `professor_matches` | user_id, openalex_id, found_at (the professors a user's last search found; the list ranks only these) |
| `csrankings_faculty` | name (CSRankings key), affiliation, country, homepage, scholar_id, orcid, areas[], area_counts jsonb (last 5 years), last_year, seen_at |
| `professor_papers` | professor_id, title, abstract, year, venue, doi, url |
| `professor_grants` | professor_id, funder, title, amount, currency, end_date, source_url |
| `professor_sources` | professor_id, source (csrankings/drafty/dblp/openreview/openalex/s2/homepage), source_id, url, fetched_at, etag, content_hash |
| `favourites` | post_id, mode, status, notes, checklist jsonb |
| `emails` | professor_id, mode, subject, body, status, sent_at, reply_text, reply_class, next_action, follow_up_at |
| `roadmap_items` | mode, title, due_date, done, source (auto/manual), post_id |
| `activity_log` | actor (user/agent), action, payload jsonb, undo_payload jsonb, created_at |
| `sources` | name, url, kind (api/rss/scrape), last_success, last_error, status |
| `runs` | kind (ingest/eval/embed/notify), started_at, finished_at, status, stats jsonb, error |
| `agent_logs` | request_text (redacted), tools jsonb, result, latency_ms, confirmed, undone |
| `llm_calls` | provider, model, task, tokens_in, tokens_out, latency_ms, cache_hit, fallback, valid |
| `feedback` | target_type (post/match/email/chat/fact), target_id, kind (up/down/wrong), note |
| `eval_cases` | input_ref, task, expected jsonb, source (manual/reported), active |
| `eval_results` | eval_run_id, case_id, actual jsonb, passed, field_errors jsonb |
| `health_scores` | date, overall, grade, components jsonb, reasons jsonb |
| `prompt_versions` | task, version, prompt, eval_score, active, created_by (human/auto) |
| `improvements` | level (L1/L2/L3), trigger, diagnosis, action, before_score, after_score, status (applied/rolled_back/suggested/done) |
| `agent_tasks` (F18) | run_id, agent (coordinator/professor_scout/program_scout/scholarship_scout/deadline_watcher/verifier/reporter), user_id, input jsonb, status, steps jsonb, tokens, cost_estimate, mode (owner/free/byok/paid), started_at, finished_at, error |
| `facts` (F18) | entity_type, entity_id, field, value jsonb, source_url, status (draft/accepted/rejected), reject_reason, found_by_agent, verified_by_run, last_verified. Audit trail only: accepted facts are copied into the typed tables (`posts`, `programs`, `waivers`, `scholarships`, `professors`), which the app reads |
| `playbooks` (F19) | program_id, scholarship_id (nullable), route_type (direct/professor_first/funded_position/assistantship/scholarship_linked/consortium/central_portal), intake, version, status (draft/accepted), last_verified |
| `playbook_steps` | playbook_id, order, title, what_to_do, documents[], submit_url, deadline_rule, cost, typical_days, common_mistakes, source_url |
| `user_files` (F19) | user_id, program_id, scholarship_id, playbook_id, mode (phd/ms), status, step_progress jsonb, notes |
| `api_keys` (F18.4) | user_id, provider, ciphertext, last4, created_at, revoked_at |
| `subscriptions` (F20) | user_id, plan (free/pro/byok), period, payment_provider (bkash/nagad/sslcommerz), payment_ref, status, expires_at |
| `usage` (F20) | user_id, date, agent_tasks, llm_tokens, cost_estimate, mode |
| `wallet_documents` (F24) | user_id, type (transcript/degree/ielts/toefl/gre/cv/sop/lor/passport/publication/work_letter), storage_path, extracted jsonb, confirmed_by_user, check_status (checked/issue), check_notes, expires_at |
| `program_gaps` (F24) | user_id, program_id or scholarship_id, requirement, status (have/insufficient/missing), action, due_date |

---

## 8. Data sources

| Need | Source |
|---|---|
| Papers, authors, affiliations | OpenAlex, Semantic Scholar, arXiv, ORCID |
| CSE faculty lists (F17) | CSRankings CSVs, Drafty CS Professors, DBLP, OpenReview, department directories, researchmap.jp (JP) |
| Funding signal | NSF Award Search, NIH RePORTER, CORDIS (ERC), NSERC, DFG GEPRIS, UKRI GtR, KAKEN, ARC |
| Positions & news | FindAPhD, EURAXESS, university job pages, lab pages (RSS / scrape) |
| Scholarships | DAAD, Erasmus Mundus, Govt of Ireland, Chevening, Fulbright, MEXT, etc. |
| Waivers & requirements | Graduate school / department pages |

Order of preference: **API → RSS → scrape**. Never scrape Google Scholar.

---

## 9. AI design

| Task | Approach |
|---|---|
| Extraction (page → JSON) | LLM with strict JSON schema (from Go structs) + validation; missing or unsure → `null` / `unclear` |
| Match score | Embedding cosine similarity (no LLM call) |
| "Why it matches" | Short LLM explanation, cached |
| Professor summary | 3 lines from the last 5 abstracts, cached |
| Email draft / doc review | Better model |
| Chat routing / simple tools | Fast small model |
| Translation (bn view) | LLM, numbers/names/dates protected |

**Hard rules:** every fact shown has a `source_url`; AI never invents deadlines, emails or funding; low confidence → ⚠️ badge.

---

## 10. Tech stack (free tier)

| Layer | Choice |
|---|---|
| Frontend | Next.js (App Router) + TypeScript + Tailwind CSS + shadcn/ui + Magic UI + Motion (Framer Motion) + dnd-kit. UI only, no business logic |
| **Backend** | **Go**: chi router, pgx + sqlc, pgvector-go, slog. Owns all business logic, the tool layer and the chat agent |
| API contract | OpenAPI (`api/openapi.yaml`) → generated typed TS client |
| Hosting | Vercel (Hobby): web project + Go API project (Go runtime). Fallback: Render / Cloud Run |
| DB / Auth / Storage | Supabase (Postgres + pgvector + Auth + Storage); Go verifies the Supabase JWT |
| AI | Go provider interface (`internal/llm`): Gemini (free) + Groq fallback for free mode; **Claude API** for BYOK/paid mode; **Claude Code on my Pro plan** for owner-mode harness runs |
| Agent tools | Go tools exposed as an **MCP server** (shared by the Go agent runner and Claude Code) |
| Embeddings | Gemini embedding (or local SPECTER2) |
| Jobs / scrapers | GitHub Actions cron (daily) running Go workers (`cmd/ingest`, `cmd/embed`) with colly/goquery |
| Notifications | Telegram Bot API + Web Push (sent from Go) |
| i18n | next-intl |
| Validation | Go: validator + strict JSON decoding · Web: Zod on API responses |

---

## 11. Non-functional requirements

- **Cost:** $0/month for infrastructure and the free plan. Respect free-tier limits (cache, batch, process only changed pages). Paid/BYOK runs use the Claude API with hard per-user caps.
- **Privacy:** sensitive documents never go to free-tier LLMs that train on inputs; private storage bucket; RLS on every table.
- **Reliability:** source health dashboard; LLM fallback on 429; Supabase kept active by the daily job.
- **Performance:** feed first paint < 2s on mobile 4G; Lighthouse ≥ 90.
- **Accessibility:** keyboard navigable, `prefers-reduced-motion` respected, WCAG AA contrast.
- **Responsive web app** (phone + desktop layouts), installable as a **PWA** (desktop window, phone home screen); dark mode default.

---

## 12. Edge cases (must handle)

- Timezones (AoE / EST / local) → normalize to UTC, show local time, assume the earliest.
- Priority vs final vs funding vs waiver deadlines.
- Rolling admissions (no date).
- Deadline changed / page 404 / URL moved → mark `stale`, never silently delete.
- Same-name professors → match by OpenAlex/ORCID ID only.
- Professor moved / retired / on sabbatical.
- Grant for postdoc only, or ending within 6 months.
- Citizenship-restricted funding → `bangladesh_eligible = no`.
- "Waiver" meaning GRE/English waiver.
- Non-English pages; PDF-only announcements; scanned PDFs (OCR).
- Duplicate posts across sources (hash + fuzzy title match).
- Prompt injection in scraped pages or pasted emails.
- LLM rate limits / outages.
- Supabase 500 MB limit → purge expired posts monthly.
- Ambiguous chat commands ("save the TUM one" when 3 exist).
- **Agents (F18):** agent loops forever or wanders off-task → step/page/token/time caps; agent finds conflicting facts on two pages → official page wins, else flag for review; site blocks bots → skip and log; free quota exhausted mid-run → finish current task, queue the rest for tomorrow; Claude Pro usage limit hit in owner mode → retry later or fall back to Gemini for public-data tasks.
- **BYOK:** invalid/revoked key → pause that user's agents and notify; key hits its spend limit → stop runs, show the reason; user deletes key mid-run → stop immediately.
- **Playbooks (F19):** scholarship rules change between seasons → playbook versioning, show "updated for 2027 intake"; route differs by nationality (e.g. APS for some countries, embassy routes) → steps filtered by the user's nationality; university has several portals (uni-assist vs direct) → program-level override.
- **Payments (F20):** payment succeeds but webhook fails → reconcile job; refund requests; shared accounts → device/session limits.
- **Trust:** a deadline we showed was wrong and the user missed it → visible correction log, notify affected users, show "always confirm on the official page" next to every deadline.

---

## 13. Milestones

**Release plan:** MVP = M0–M10 (+ F21 trust basics, F23 launch countries, F24-lite in M9). v1 = M11, M11b, M12, landing part of M14. Later = M13, demo/video part of M14.

| # | Milestone | Scope |
|---|---|---|
| M0 | Setup | Monorepo (`/api` Go + `/web` Next.js), Supabase, OpenAPI client, both Vercel deploys, design tokens, CLAUDE.md/AGENTS.md |
| M1 | Onboarding + Profile | F1, F2, F3 |
| M2 | Professor matcher | OpenAlex/Semantic Scholar, embeddings, Detail page professor section |
| M2b | CSE professor discovery | F17 in slices. **Slice 1 (built):** research areas in onboarding, weekly `cmd/profseed` (CSRankings), ORCID → OpenAlex resolution, area + country + activity filter, homepage link. **Slice 2 (built):** contact routes: only professors with a way to reach them are listed (email, homepage, or website/LinkedIn from their ORCID record); email taken only from a page on their university's own domain, with source; robots.txt respected; each user ranks only their own search results; ⚠️ when OpenAlex has only part of a person's papers. **Next:** recruiting extraction, emails behind contact pages/JavaScript, university website verification (17.3b), funding, score breakdown, DBLP/OpenReview/Drafty |
| M3 | Scholarship feed + Waiver | F5, F6 (curated data first) |
| M4 | Favourites + Detail page | F8, F9 |
| M5 | Email generator + Tracker | F10, F11 (paste mode) |
| M6 | Chat agent | F13 with tools for everything above |
| M7 | Roadmap + Notifications | F12, F14 |
| M8 | PhD/MS daily feed + Requirements portal | F4, F7, scrapers |
| M9 | Document Wallet lite + trust basics + Bangla polish | F24-lite (typed scores + document checklist + gap check, no uploads), F21 (sources, disclaimers, scam guide), F1 |
| M10 | Health Score + self-improvement | F16: eval runner, scoring, Health page, L1/L2 loop, L3 suggestions |
| M11 | Agent harness (owner mode), launch countries USA · Germany · UK | F18 + F23: MCP tool server, Coordinator, scouts, Verifier, Reporter; shared research layer; Claude Code owner runs on my Pro plan; `/agents` activity page; eval cases per country |
| M11b | Document Wallet uploads (v1) | F24 uploads, processed only on owner/BYOK/paid paths |
| M12 | Route discovery + My File | F19: agent-generated route maps per saved program, "why this is good for you", paper bridge + outreach guide, submission guides, student edge cases |
| M13 | Modes + payments (later) | Free (Gemini quotas), BYOK (encrypted keys, usage page), Pro plan with bKash/SSLCommerz (after CSRankings is removed or permitted), per-user caps, trust pages (F21) |
| M14 | Landing + demo | F22: landing, `/demo`, video, architecture section |

**Note:** logging starts in **M0** (`runs`, `llm_calls`, `agent_logs` tables + slog), the golden eval set starts in **M3**, and feedback buttons ship with each feature. M10 turns this data into the score and the improvement loop.

---

## 14. Success metrics (personal)

- **Harness Health Score ≥ 85 (grade B or better) for 4 weeks in a row.**
- Time to find 10 aligned professors: < 10 minutes (vs hours).
- 0 missed deadlines.
- Email reply rate tracked; positive replies ≥ 10%.
- ≥ 90% of daily actions done via chat.

---

## 15. Risks

| Risk | Mitigation |
|---|---|
| Scrapers break | Source health checks, API-first |
| Wrong AI facts | Source link + last_verified + ⚠️ confidence |
| Free tier changes | Provider abstraction, config-only switch |
| Scope creep | Follow milestones strictly |
| Spammy emails | Human confirm, rate limit, personalization required |
| CSRankings is non-commercial (CC BY-NC-ND) | Used only while the app is free; before charging, remove it (OpenAlex topic search still works) or get permission |
| Agents write wrong facts | Verifier agent, draft → accepted flow, source on every fact, eval cases per launch country |
| Paid users on free Gemini tier | Paid plans use paid model tiers only; documents never sent to the free tier |
| OpenAlex daily budget (no key: ~1,000 requests/day shared per IP) | Set `OPENALEX_API_KEY` in production; batch ORCID lookups (≤ 100 per request); 7-day professor cache |

---

## 16. Open questions

- ~~Which countries are top priority?~~ Decided: **USA, Germany, UK** (F23).
- Telegram or web push as the primary notification channel?
- Check Anthropic's consumer terms for scheduled Claude Code runs in owner mode (my own use) before M11.
- Local SPECTER2 vs Gemini embeddings (quality vs simplicity)?
