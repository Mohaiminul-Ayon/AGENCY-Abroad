# Agent Abroad — Product Requirements Document (PRD)

> **Version:** 0.2 (MVP, multi-user)
> **Owner:** Ayon (developer)
> **Last updated:** 2026-12-06
> **Status:** Draft → ready for build

---

## 1. Overview

**Agent Abroad** is a personal, AI-powered study-abroad assistant. It finds fully funded PhD/Masters opportunities, scholarships, and application fee waivers, matches me with professors whose research aligns with mine, writes personalized cold emails, and tracks every email and application, all from one place. Most actions can be done by **typing into a chat bar**, so I don't have to do things manually.

**One-line pitch:** "Find the right professor, the right funding, and the right deadline, then let the agent do the busywork."

**Hosting:** `ayon-abroad-agency.vercel.app` (later: a custom domain). Public pages: `/privacy`, `/terms` (linked from the Google OAuth consent screen).
**Budget:** $0. Free tiers only (see §10).

---

## 2. Problem

- Funded positions, scholarships and waivers are scattered across hundreds of sites, Facebook groups, and lab pages.
- Deadlines vary (priority vs final vs funding vs waiver) and change every year.
- Finding professors whose work actually aligns with my papers takes hours per university.
- Cold emails are slow to personalize, and replies are hard to track.
- Application fees ($50–$150 each) add up fast; waiver info is hidden and unclear.

---

## 3. Goals & Non-goals

### Goals (MVP)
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

### Non-goals (MVP)
- Payments, teams/shared workspaces, admin console, native mobile app (PWA only).
- Auto-submitting university applications.
- Auto-sending emails without my explicit "yes".
- Reading other people's Gmail (no Google restricted-scope review).
- 100% coverage of all opportunities worldwide.

---

## 4. User

**Users:** anyone who signs up with Google (PRD v0.2). **Primary persona:** a Bangladeshi student applying abroad for PhD and/or Masters, comfortable with tech, prefers Bangla + English, wants minimal manual work.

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
- **Shared:** Profile, papers, scores, Document Vault (CV shared, SOP versioned per target), notifications (tagged 🔵 PhD / 🟣 MS).
- In Masters mode, the professor section shows only where relevant (research/thesis MS, Japan MEXT, Korea, German research MS).

**AC:** Toggling switches all mode-scoped views instantly; shared data is not duplicated.

### F4. Feed (per mode), updated daily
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

**Rules:** Only show emails published on official university pages. Verify current affiliation via OpenAlex. No bulk export.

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
`search_feed`, `get_post`, `add_favourite`, `update_status`, `find_professors`, `draft_email`, `send_email` (confirm required), `log_reply`, `update_profile`, `add_to_roadmap`, `set_reminder`, `review_document`, `change_settings`, `switch_mode`, `undo_last_action`.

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

### F15. Document vault
- Upload CV, SOPs (versioned per target), transcripts, test reports, LORs.
- AI review of SOP/CV against a specific professor or program (editor, not writer).
- Track which version was sent where.
- Sensitive files: private bucket, never sent to a free-tier LLM that trains on data.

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
| CSRankings (GitHub CSVs) | Faculty name, affiliation, homepage, Google Scholar ID, ORCID; per-area publication counts by year (`generated-author-info.csv`); country (`country-info.csv`) | Weekly download of raw CSVs |
| Drafty – CS Professors (Brown) | US/Canada CS faculty: rank (Assistant/Associate/Full), subfield, join year, homepage | Weekly import (CSV export) |
| DBLP | Publication list per researcher, homepage links, disambiguated IDs (e.g. `Name 0001`) | API / monthly dump |
| OpenReview | AI/ML profiles, current institution, homepage, top-venue papers | API |
| Semantic Scholar | Homepage, latest papers + abstracts, citations | API (key) |
| OpenAlex | Current institution, topics, recent works, ORCID | API |
| Professor homepage / department directory | Public email, title, "prospective students" / recruiting text, lab page | Polite fetch + extraction |
| Funding | Active grants (amount, end date) | NSF (US), NSERC (CA), DFG GEPRIS (DE), CORDIS/ERC (EU), UKRI GtR (UK), KAKEN (JP), ARC (AU) |
| Japan (MEXT) | Japanese researcher profiles | researchmap.jp |

Google Scholar IDs are stored only as identifiers taken from CSRankings; Google Scholar itself is never scraped.

**CSRankings licence:** its data is CC BY-NC-ND 4.0 (non-commercial). Decision (2026-12-06): use it **while Agent Abroad is free**. Every professor from it credits "CSRankings" with a link (attribution). **Before charging users, drop CSRankings or get written permission** from its maintainer (see §15). Drafty's licence is unconfirmed; check it before importing.

**Visibility:** professor data from these sources is shown only to signed-in users (RLS), never on public or demo pages.


###17.3 Architecture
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
          │ (name + institution) ; one canonical professor row │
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
| Papers + embeddings refresh | Weekly |
| Funding refresh | Monthly |

#### 17.6 Edge cases
- Homepage missing, dead (404) or redirected → mark `homepage_status`, try DBLP / Semantic Scholar / department directory.
- JavaScript-rendered pages with no email in HTML → mark `needs_manual`; headless fetch only if allowed and necessary.
- Multiple emails (lab, admin, personal) → prefer university domain + name match; skip `info@`, `admin@`, `office@`.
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
- ≥ 80% of filtered professors have a working homepage; ≥ 60% have a public email found.
- Every email has `email_source_url`; every professor has `sources[]` and `last_verified`.
- Email extraction passes ≥ 95% of eval cases (≥ 50 saved homepage fixtures).
- `find_professors` in chat supports: "AI professors in Germany with funding", "who in Canada works on NLP and is recruiting?".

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
| `documents` | type, version, target_program_id, storage_path, reviewed_at |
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
| AI | Go provider interface (`internal/llm`): Gemini (free) primary, Groq (free, OpenAI-compatible) fallback |
| Embeddings | Gemini embedding (or local SPECTER2) |
| Jobs / scrapers | GitHub Actions cron (daily) running Go workers (`cmd/ingest`, `cmd/embed`) with colly/goquery |
| Notifications | Telegram Bot API + Web Push (sent from Go) |
| i18n | next-intl |
| Validation | Go: validator + strict JSON decoding · Web: Zod on API responses |

---

## 11. Non-functional requirements

- **Cost:** $0/month. Respect free-tier limits (cache, batch, process only changed pages).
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

---

## 13. Milestones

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
| M9 | Document vault + Bangla translation polish | F15, F1 |
| M10 | Health Score + self-improvement | F16: eval runner, scoring, Health page, L1/L2 loop, L3 suggestions |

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
| OpenAlex daily budget (no key: ~1,000 requests/day shared per IP) | Set `OPENALEX_API_KEY` in production; batch ORCID lookups (≤ 100 per request); 7-day professor cache |

---

## 16. Open questions

- Which countries are top priority for the first scrapers?
- Telegram or web push as the primary notification channel?
- Local SPECTER2 vs Gemini embeddings (quality vs simplicity)?
