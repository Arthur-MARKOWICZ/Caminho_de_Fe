# SPEC: Arquitetura básica do MVP offline — Caminhos da Fé

## Problem Statement

O Caminhos da Fé precisa de uma base arquitetural clara antes de escolher linguagem ou framework. Há dúvida entre sistema web online, app mobile/desktop offline, e entre SQL e NoSQL. A VPS Hostinger (KVM 2, 8 GB RAM) será compartilhada com outros projetos quando houver fase online, então a solução não pode ser pesada. Sem essas decisões, qualquer implementação arrisca escopo errado (plataforma cedo demais) ou travar a evolução para produto público.

## Solution

No MVP, o produto é um **app web local no navegador**, usado só pelo autor, **offline**, para validar conteúdo e experiência de aprendizado. O conteúdo educacional vive em **arquivos versionados** no repositório e é carregado para um runtime local com **SQLite** (progresso, quizzes tentados, XP locais). Desktop nativo, mobile e a plataforma online (contas, sync, admin sem rebuild, PostgreSQL) ficam **depois do MVP**, no horizonte de plataforma pública em 6–12 meses, com caminho de migração já previsto.

## User Stories

1. As a learner (author on MVP), I want to open the app in the browser without needing a remote server, so that I can study offline on my machine.
2. As a learner, I want to browse learning trails (trilhas), so that I can choose what to study next.
3. As a learner, I want to open a course organized into modules and lessons, so that learning feels progressive and structured.
4. As a learner, I want to read lesson content rendered from the versioned content package, so that what I see matches the editorial source of truth.
5. As a learner, I want to mark a lesson as completed, so that I can track what I already studied.
6. As a learner, I want to resume the last activity I left unfinished, so that I do not lose my place.
7. As a learner, I want to see progress indicators per trail/course/module, so that I know how far I have gone.
8. As a learner, I want to navigate freely between contents, so that I am not forced into a single path.
9. As a learner, I want to take quizzes (multiple choice, true/false, and other MVP types), so that I can check understanding.
10. As a learner, I want automatic correction with explanations, so that mistakes become learning opportunities.
11. As a learner, I want my quiz attempts and scores stored locally, so that I can review history on this device.
12. As a learner, I want basic XP/levels tied to educational progress, so that I feel continuity without spiritual scoring of faith.
13. As a learner, I want a basic glossary of Catholic terms, so that I can look up vocabulary while studying.
14. As a learner, I want a knowledge library with filters/categories, so that I can explore topics outside a trail.
15. As a learner, I want biblical and Catechism references attached to content, so that I can deepen study from trusted sources.
16. As a learner, I want an initial historical timeline, so that I can situate Church history chronologically.
17. As a learner, I want favorites/bookmarks stored locally, so that I can return to important items.
18. As a content author, I want lesson, quiz, glossary, and timeline content to live as versioned files (Markdown/JSON/YAML), so that I can edit and review them in Git without a CMS.
19. As a content author, I want the local runtime to reload or re-seed from those files, so that content changes appear without inventing an online admin yet.
20. As a content author, I want each content item to carry editorial metadata (references, revision dates, doctrinal vs historical vs interpretive nature), so that trust and review policy are preserved from day one.
21. As a content author, I want the MVP content set to cover an Introduction trail, a Church History trail, a Sacraments trail, a symbols library slice, ~30–50 lessons, ~100 questions, and a key-events timeline, so that the learning loop can be validated end-to-end.
22. As a developer, I want a single Content Runtime seam between the content package and the app, so that tests and future online APIs replace only one boundary.
23. As a developer, I want SQLite as the local SQL store for progress and runtime indexes, so that the data model stays relational and portable.
24. As a developer, I want the schema to separate educational content from per-learner progress, so that migrating to multi-user online later is straightforward.
25. As a developer, I want a documented migration path from SQLite to PostgreSQL, so that the public platform phase does not require a redesign of entities.
26. As a future platform operator, I want the MVP architecture not to assume cloud sync, so that offline validation stays honest and cheap.
27. As a future platform operator, I want accounts, cross-device progress sync, and admin publishing without app rebuild to be deferred cleanly, so that they can land when the product goes public.
28. As a future platform operator, I want the eventual online deployment to stay light on a shared Hostinger VPS (2 vCPU / 8 GB), so that it coexists with other projects.
29. As a future mobile/desktop user, I want native desktop and mobile clients deferred until after MVP, so that content and UX stabilize before multi-client packaging.
30. As a learner after MVP, I want the same conceptual model (trails, lessons, quizzes, progress) when the product moves online, so that the experience does not feel like a different product.
31. As a content author, I want search by keywords over the local content package, so that I can verify findability of materials.
32. As a learner, I want related contents suggested from structured relations in the content package, so that exploration stays coherent.
33. As a learner, I want flashcards or memory-style activities only if they are already represented in the content package for MVP, so that scope stays controlled.
34. As a developer, I want language/framework choice deferred until after this architecture is accepted, so that stack debate does not reopen delivery mode or database decisions.
35. As a future admin, I want today’s file-based content to be importable into an online CMS later, so that editorial work in the MVP is not throwaway.
36. As a learner, I want the app to work responsively on my computer browser (and usable viewport sizes), so that early UX validation includes layout realities.
37. As a learner, I want accessibility basics (readable contrast, keyboard navigation, image descriptions where present), so that quality bar starts early.
38. As a developer, I want no requirement for Redis or other cache layers in MVP or early online, so that the shared VPS stays simple.
39. As a product owner, I want out-of-scope items explicitly listed, so that desktop, mobile, and online multi-user work do not leak into MVP delivery.
40. As a product owner, I want success of MVP judged by whether the learning loop (open trail → study lesson → quiz → see progress) works with real content, so that infrastructure is not mistaken for product validation.

## Implementation Decisions

### Delivery mode

- MVP delivery is **offline / local only** (no required remote backend).
- Target audience for MVP is **the author alone**.
- Public multi-user platform remains the **6–12 month** destination, not the MVP.
- When online later: light deployment on the existing Hostinger VPS (KVM 2, shared with other workloads); prefer a simple modular monolith over heavy multi-service stacks.

### Client

- MVP client is a **local web app in the browser**.
- **Native desktop and mobile are post-MVP** (not “end of MVP”).
- Online web client should reuse the same domain concepts validated in the local web MVP.

### Persistence

- Database paradigm: **SQL** (not NoSQL).
- MVP store: **SQLite** for local progress, attempts, bookmarks, gamification state, and any runtime indexes derived from content.
- Future online store: **PostgreSQL** (migrate when multi-user / server phase starts).
- No distributed or in-memory cache products as a default dependency.

### Content

- **Source of truth:** versioned repository files (Markdown and/or JSON/YAML), not an online CMS in MVP.
- Files **seed / feed** SQLite for local runtime needs; editing happens in Git.
- Content must support editorial metadata aligned with the project policy (sources, revision, doctrinal vs historical vs interpretive).
- Keep content package shape import-friendly for a future admin API.

### Domain modules (logical; language-agnostic)

- **content-package:** trails, courses, modules, lessons, library entries, glossary, timeline events, references, quiz definitions.
- **learning-runtime (Content Runtime):** loads package, exposes catalog and lesson/quiz flows to the UI.
- **progress:** completion, last activity, attempts, scores, bookmarks.
- **gamification (MVP-thin):** XP/levels/achievements derived from educational actions, stored locally.

### Sync and accounts

- No cloud sync in MVP; progress is **device-local**.
- No authentication/registration required in MVP.
- Accounts, password recovery, cross-device sync, and publish-without-rebuild admin arrive only in the online phase.

### Explicit non-decisions (deferred)

- Programming language and frameworks (front and back).
- Exact file schema for Markdown/JSON (to be detailed in a follow-up change).
- Exact SQLite physical schema (entities follow the proposal’s conceptual model: User optional/local profile, Course, Module, Lesson, ContentReference, Category, Quiz, Question, AnswerOption, QuizAttempt, UserProgress, Achievement, etc., adapted to single-learner local use).
- Object storage, Docker production topology, and CI/CD for the online phase.

## Testing Decisions

### Good tests

- Test **external behavior** of the Content Runtime, not UI internals or SQL dialect details.
- Prefer assertions on: given a content package fixture → catalog visibility → complete lesson → progress resumes → quiz grades from package answers → attempt history retained after reload.
- Do not test framework wiring, file path strings as business logic, or private helpers.

### Primary seam (confirm with stakeholder)

- **One seam: Content Runtime** — boundary between the versioned content package and the local learning application (including SQLite-backed progress).
- No separate test seams for “database access” or “UI components” at architecture level unless a future change proves necessary.
- There is no prior art in the repo yet (no application code); first tests should hang off this seam with fixture content packages.

### Modules under test via that seam

- Content load/seed from package fixtures.
- Learning flows (trail → lesson completion → resume).
- Quiz correction and attempt persistence.
- Progress and thin gamification reads after actions.

## Out of Scope

- Online hosting, API server, authentication, LGPD operationalization for multi-user data.
- Cross-device sync and cloud backup of progress.
- Administrative CMS UI for publishing without rebuild.
- Native desktop and mobile applications.
- Map of Christian expansion, rich symbol explorer, audio/video, AI assistant, learning community.
- Choosing or implementing a specific language/framework stack.
- Production hardening on the VPS (beyond the constraint that the future online system must stay light).
- NoSQL document stores, Redis, and other cache layers.

## Further Notes

- Source of product intent: `ideia-do-projeto.md` (educational platform for Catholicism) filtered by the architecture grill decisions (offline MVP, SQL, local web, file-based content).
- Hostinger VPS fact used as constraint for the **future** online phase only: KVM 2, 2 vCPU, 8 GB RAM, 100 GB disk, already running other workloads.
- After acceptance, natural follow-ups: `/openspec-propose` for an OpenSpec change, then content-package format + Content Runtime implementation tickets (`/to-tickets` if desired).
- Language/stack should be decided in a separate short grill or propose step once this architecture spec is accepted.
