# local-web-app Specification

## Purpose

TBD - Update Purpose after archive.

## Requirements

### Requirement: Learner marks a lesson completed with an explicit control
The local web app SHALL provide an explicit control on the lesson screen that marks that lesson completed, only for lessons without a quiz. Opening the lesson MUST NOT mark it completed.

#### Scenario: Button completes, opening does not
- **GIVEN** a listed lesson without a quiz that is not completed
- **WHEN** the learner opens that lesson
- **THEN** the lesson is not completed
- **AND** when the learner uses the complete control
- **THEN** the lesson is completed

### Requirement: Opening a lesson records last activity
When the learner opens a listed lesson from the catalog, the local web app SHALL record last activity as that catalog path.

#### Scenario: Opening a lesson stores the path
- **GIVEN** a lesson listed under a catalog path
- **WHEN** the learner opens that lesson from that path
- **THEN** last activity is that catalog path

### Requirement: Home offers resume without redirecting
When last activity exists, the home screen SHALL show a continue control that opens that catalog path. Opening the application MUST still show the trail list and MUST NOT redirect to last activity.

#### Scenario: Continue on home, trails remain
- **GIVEN** last activity is a listed lesson path
- **WHEN** the learner opens the application on the home screen
- **THEN** a continue control that leads to that path is visible
- **AND** trail titles remain visible
- **AND** the app does not navigate away from home by itself

### Requirement: Continue is absent when there is no last activity
When there is no last activity, the home screen MUST NOT show a continue control.

#### Scenario: Fresh visit has no continue
- **GIVEN** there is no last activity
- **WHEN** the learner opens the application on the home screen
- **THEN** no continue control is shown
- **AND** trail titles remain visible

### Requirement: Trail, course, and module lists show completion fractions
The local web app SHALL show, on each trail, course, and module listing, the completed-of-total fraction of unique lessons in that subtree, obtained from progress through the Content Runtime.

#### Scenario: Fractions appear on catalog cards
- **GIVEN** a trail that lists two lessons, one of which is completed
- **WHEN** the learner views the home screen
- **THEN** that trail shows 1 of 2
- **AND** when the learner views a module that lists those two lessons
- **THEN** that module shows 1 of 2

### Requirement: Completed lessons show a mark in the module list
The local web app SHALL mark a completed lesson in the module's lesson list and MUST NOT mark a lesson that is not completed.

#### Scenario: Check only on completed lesson
- **GIVEN** a module that lists two lessons
- **AND** only the second listed lesson is completed
- **WHEN** the learner views that module
- **THEN** the second lesson is shown as completed
- **AND** the first lesson is not shown as completed

### Requirement: Lesson with a quiz offers the quiz instead of manual completion
On the screen of a lesson that has a quiz, the local web app SHALL show a control that opens the quiz and MUST NOT show the manual complete control.

#### Scenario: Quiz control replaces complete control
- **GIVEN** a listed lesson with a quiz
- **WHEN** the learner opens that lesson
- **THEN** a control to take the quiz is visible
- **AND** no manual complete control is visible

### Requirement: Learner answers a quiz and submits it once
The quiz screen SHALL show every question with its options and allow submission only when every question has a chosen option.

#### Scenario: Submit waits for all answers
- **GIVEN** the quiz screen of a two-question quiz
- **WHEN** the learner has answered only the first question
- **THEN** submission is not available
- **AND** when the learner answers the second question
- **THEN** submission becomes available

### Requirement: Quiz screen shows the correction
After submission, the quiz screen SHALL show the score, and for each question whether it was correct, the correct option, and the explanation. When the attempt passes, it SHALL state that the lesson is completed; when it fails, it SHALL offer to try again.

#### Scenario: Failed attempt shows correction and retry
- **GIVEN** the quiz screen of a quiz without declared threshold
- **WHEN** the learner submits an attempt with one wrong answer
- **THEN** the score, the correct option, and the explanation of each question are shown
- **AND** a control to try again is shown
- **AND** the lesson is not shown as completed

### Requirement: Quiz screen shows attempt history
The quiz screen SHALL list previous attempts newest first with date and score, and SHALL let the learner see each attempt's per-question answers, marking questions that were removed from the package.

#### Scenario: History after two attempts
- **GIVEN** the learner submitted two attempts for a quiz
- **WHEN** the learner opens that quiz screen
- **THEN** both attempts are listed, newest first, with date and score

### Requirement: Catalog lists mark lessons to review
The module's lesson list and the lesson screen SHALL mark a lesson whose quiz state is failed or passed with errors, and MUST NOT mark lessons with a perfect quiz or without attempts.

#### Scenario: Passed-with-errors lesson is marked
- **GIVEN** a module listing a lesson whose quiz state is passed with errors
- **WHEN** the learner views that module
- **THEN** that lesson shows both the completed mark and the review mark

### Requirement: Review page lists lessons to review
The local web app SHALL provide a page, reachable from every screen, that lists the lessons to review with their state and best score, each with a control that opens its quiz. When there is nothing to review, the page SHALL say so.

#### Scenario: Review page opens the quiz
- **GIVEN** a lesson whose quiz state is failed
- **WHEN** the learner opens the review page
- **THEN** that lesson is listed as failed with its best score
- **AND** its control opens that lesson's quiz

#### Scenario: Empty review page
- **GIVEN** no quiz in state failed or passed with errors
- **WHEN** the learner opens the review page
- **THEN** the page states that there is nothing to review

### Requirement: Detail screens show the editorial block
The lesson, library entry, timeline event, prayer, saint, and quiz screens SHALL show an editorial block. The block has the nature label (Doutrinária, Histórica, or Interpretativa), the references, the publication and review dates, and the editor when present. The editorial status SHALL NOT be shown.

#### Scenario: Lesson shows nature and dates
- **GIVEN** a lesson with `natureza: historica`, a publication date of 2026-05-01, and a review date of 2026-06-10
- **WHEN** the learner opens the lesson screen
- **THEN** the screen shows the label "Histórica" and both dates

#### Scenario: Draft status is not shown
- **GIVEN** a lesson whose editorial status is `draft`
- **WHEN** the learner opens the lesson screen
- **THEN** the screen shows its nature label and no draft or published indicator

#### Scenario: Missing revision fields are omitted
- **GIVEN** a timeline event with only `natureza`
- **WHEN** the learner opens the event screen
- **THEN** the screen shows the nature label and no empty date, editor, or references section

#### Scenario: Prayer shows nature and references
- **GIVEN** a prayer with `natureza: doutrinaria` and a `biblia` reference
- **WHEN** the learner opens the prayer screen
- **THEN** the screen shows the label "Doutrinária" and the reference

#### Scenario: Saint shows nature and references
- **GIVEN** a saint with `natureza: historica` and a `magisterio` reference
- **WHEN** the learner opens the saint screen
- **THEN** the screen shows the label "Histórica" and the reference

### Requirement: References are grouped by source kind
The editorial block SHALL list references grouped by kind in this order: Catecismo, Bíblia, Concílio, Magistério, Outras. Within a group, references keep the package order. A reference with a URL SHALL be a link that opens outside the app; a reference without a URL SHALL be plain text.

#### Scenario: Groups follow the source hierarchy
- **GIVEN** a lesson listing a `biblia` reference, then a `catecismo` reference
- **WHEN** the learner opens the lesson screen
- **THEN** the Catecismo group appears before the Bíblia group

#### Scenario: Reference with URL is a link
- **GIVEN** a reference with citation `§1213` and an https URL
- **WHEN** the learner opens the screen
- **THEN** `§1213` is a link to that URL that opens in a new tab

### Requirement: Glossary terms show a compact nature label
Each term in the glossary list SHALL show a compact nature label next to the term. When the term has references, they SHALL be available in a collapsed section that the learner can expand.

#### Scenario: Term shows its nature
- **GIVEN** a glossary term with `natureza: doutrinaria`
- **WHEN** the learner opens the glossary
- **THEN** the term shows the label "Doutrinária"

#### Scenario: References start collapsed
- **GIVEN** a glossary term with one reference
- **WHEN** the learner opens the glossary
- **THEN** the reference is hidden until the learner expands the term's references

### Requirement: Detail screens and glossary terms offer a favorite control
The lesson, library entry, and timeline event screens, and each term in the glossary list, SHALL show a control that favorites the item when it is not a favorite and unfavorites it when it is. The control SHALL expose its current state to assistive technologies and be operable by keyboard.

#### Scenario: Favoriting from the lesson screen
- **GIVEN** a lesson that is not a favorite
- **WHEN** the learner activates the favorite control on its screen
- **THEN** the control shows the lesson as a favorite
- **AND** the lesson appears on the favorites page

#### Scenario: Unfavoriting a glossary term
- **GIVEN** a glossary term that is a favorite
- **WHEN** the learner activates its favorite control in the glossary list
- **THEN** the control shows the term as not a favorite
- **AND** the term no longer appears on the favorites page

### Requirement: Favorites page lists favorites with links
The local web app SHALL provide a favorites page, reachable from every screen, that lists favorites newest first with their title and kind. Each available favorite SHALL open its item: lessons at their first catalog path, library entries and timeline events at their screens, and glossary terms at the term in the glossary. When there are no favorites, the page SHALL say so.

#### Scenario: Glossary favorite opens the term
- **GIVEN** a favorited glossary term
- **WHEN** the learner opens it from the favorites page
- **THEN** the glossary is shown with that term in view

#### Scenario: Empty favorites page
- **GIVEN** no favorites
- **WHEN** the learner opens the favorites page
- **THEN** the page states that there are no favorites

### Requirement: Unavailable favorites can be removed from the favorites page
The favorites page SHALL show a favorite whose item is no longer in the package as unavailable, without a link, and with a control that removes it.

#### Scenario: Removing an unavailable favorite
- **GIVEN** a favorite marked unavailable
- **WHEN** the learner activates its remove control
- **THEN** the favorite is no longer listed

### Requirement: Home shows level and XP
The home screen SHALL show the learner's level, total XP, and how much XP is missing to reach the next level, obtained from progress through the Content Runtime.

#### Scenario: After completing a lesson
- **GIVEN** an empty learner store
- **WHEN** the learner completes a lesson without a quiz and returns home
- **THEN** the home screen shows level 1, 30 XP, and 70 XP to the next level

### Requirement: Quiz result shows the XP earned
After submission, the quiz screen SHALL show the XP awarded by that submission, including when it is 0.

#### Scenario: First perfect attempt
- **GIVEN** a lesson with a quiz and no attempts
- **WHEN** the learner submits a perfect attempt
- **THEN** the result shows 130 XP earned

### Requirement: Gamification uses neutral language
The local web app SHALL present levels only as "Nível" followed by the number, and XP only as a measure of study progress. It MUST NOT name levels, XP, or favorites with religious titles or describe them as spiritual merit.

#### Scenario: Level label
- **GIVEN** a learner at level 3
- **WHEN** the home screen shows the level
- **THEN** it reads "Nível 3"

### Requirement: Learner can sign up, sign in, and sign out
The web app SHALL provide screens to register and to sign in with email and password, and a control to sign out. The header SHALL show whether the learner is signed in, based on the current account.

#### Scenario: Sign in shows the signed-in state
- **GIVEN** a registered learner
- **WHEN** the learner signs in
- **THEN** the header shows the signed-in state

#### Scenario: Sign out returns to the visitor state
- **GIVEN** a signed-in learner
- **WHEN** the learner signs out
- **THEN** the header shows the visitor state

### Requirement: Reading stays open and account actions invite to sign in
Without an account, the web app SHALL still show catalog, lessons, library, glossary, and timeline. In place of marking a lesson completed, favoriting, and showing progress and XP, it SHALL show an invitation to sign in. After a quiz submitted without an account, the result SHALL show the correction and a message that signing in is needed to save progress and earn XP.

#### Scenario: Visitor sees an invitation instead of the complete control
- **GIVEN** a visitor on a lesson without a quiz
- **THEN** the screen shows an invitation to sign in instead of the complete control

#### Scenario: Visitor quiz result
- **WHEN** a visitor submits a quiz
- **THEN** the screen shows the correction and the message to sign in to save progress

### Requirement: Expired session returns the learner to the invitation
When any request answers 401 `auth_required`, the web app SHALL clear its signed-in state and show the invitation to sign in, from one single handling point.

#### Scenario: Session expires while browsing
- **GIVEN** a signed-in learner whose session has expired
- **WHEN** the learner completes a lesson
- **THEN** the app shows the signed-out state and the invitation to sign in

### Requirement: Timeline is reachable from every screen
The local web app SHALL offer, on every screen, navigation to the timeline page.

#### Scenario: Header link opens the timeline
- **GIVEN** the learner is on a lesson screen
- **WHEN** the learner uses the timeline link
- **THEN** the timeline page opens

### Requirement: Timeline page groups events by century
The timeline page SHALL list events in the order the runtime provides, each with its date label, title, and summary, grouped under a heading per century of the event's start year. Centuries before Christ SHALL be labelled as such. When there are no events, the page SHALL say so.

#### Scenario: Events appear under their century
- **GIVEN** events in years -4, 313, 325, and 1054
- **WHEN** the learner opens the timeline page
- **THEN** the headings are, in order, century I a.C., century IV, and century XI
- **AND** the events from 313 and 325 both appear under century IV

#### Scenario: Century boundaries
- **WHEN** the century of a start year is computed
- **THEN** year 100 is century I, year 101 is century II, year -1 is century I a.C., and year -100 is century I a.C.

### Requirement: Timeline event screen shows the explanation
Opening an event from the timeline SHALL show its title, date label, and Markdown explanation rendered as readable text, with a way back to the timeline. An unknown event SHALL show a not-found message.

#### Scenario: Event opens from the list
- **GIVEN** the timeline page lists event `edito-de-milao`
- **WHEN** the learner opens it
- **THEN** the event screen shows its title, date label, and rendered explanation

#### Scenario: Unknown event shows not found
- **WHEN** the learner opens the event screen for an unknown identifier
- **THEN** the screen states that the event was not found

### Requirement: Library and glossary are reachable from every screen
The local web app SHALL offer, on every screen, navigation to the library page and to the glossary page.

#### Scenario: Header links open library and glossary
- **GIVEN** the learner is on a lesson screen
- **WHEN** the learner uses the library link
- **THEN** the library page opens
- **AND** the glossary link is also available

### Requirement: Library page filters by category
The library page SHALL list entry summaries and offer one filter per declared category plus an option for all categories. Choosing a category SHALL show only that category's entries.

#### Scenario: Category filter restricts the list
- **GIVEN** entries in categories `simbolos` and `liturgia`
- **WHEN** the learner chooses the `simbolos` filter
- **THEN** only `simbolos` entries are listed
- **AND** choosing all categories lists every entry again

### Requirement: Library page searches title and summary
The library page SHALL offer a text search over entry title and summary that ignores accents and letter case, combined with the active category filter. When nothing matches, the page SHALL say so.

#### Scenario: Unaccented query finds accented title
- **GIVEN** an entry titled `Pomba do Espírito`
- **WHEN** the learner searches `espirito`
- **THEN** that entry is listed

#### Scenario: Search with no match says so
- **GIVEN** the library page with entries
- **WHEN** the learner searches a text that matches no entry
- **THEN** the page states that nothing was found

### Requirement: Library entry screen shows the full entry
Opening an entry from the library SHALL show its title, category, and Markdown body rendered as readable text, with a way back to the library. An unknown entry SHALL show a not-found message.

#### Scenario: Entry opens from the list
- **GIVEN** the library page lists entry `cruz`
- **WHEN** the learner opens it
- **THEN** the entry screen shows its title, category, and rendered body

### Requirement: Glossary page lists and searches terms
The glossary page SHALL list every term with its rendered definition in alphabetical order and offer a text search over term and definition that ignores accents and letter case. When nothing matches, the page SHALL say so.

#### Scenario: Search narrows the glossary
- **GIVEN** terms `Eucaristia` and `Diácono`
- **WHEN** the learner searches `diacono`
- **THEN** only `Diácono` is listed with its definition

### Requirement: App opens locally without a remote backend
The learner SHALL be able to open Caminhos da Fé in a web browser on the local machine without depending on any remote backend or hosted service.

#### Scenario: Open the app on the local machine
- **GIVEN** the local application is running on the learner's machine
- **WHEN** the learner opens the application in the browser
- **THEN** the application loads successfully
- **AND** no remote backend is required for that load

### Requirement: First lesson is displayed in the browser
The local web app SHALL display the title and body of the lesson exposed by the Content Runtime so the learner can read it in the browser.

#### Scenario: Lesson from the runtime appears in the UI
- **GIVEN** the Content Runtime exposes a lesson with a title and a body
- **WHEN** the learner opens the application in the browser
- **THEN** the lesson title is visible
- **AND** the lesson body is visible as readable content (not as raw package file paths)

### Requirement: MVP stack is recorded in the repository
The repository SHALL record, in versioned documentation, that the MVP is a local web app and which language and framework it uses, so a contributor can start the app without guessing the stack.

#### Scenario: Contributor finds how to run the local app
- **GIVEN** a clone of the repository
- **WHEN** a contributor reads the versioned project documentation at the repository root
- **THEN** the documentation states that the MVP runs locally in the browser
- **AND** it names the language and framework chosen for the MVP

### Requirement: Glossary term has its own address
A web app SHALL expose each glossary term at `/glossario/<id>`, showing the glossary with that term open and in view. The legacy `/glossario#<id>` SHALL keep opening the same term, and favorites of glossary terms SHALL link to the new address.

#### Scenario: Term address opens the term
- **GIVEN** the glossary term `bispo`
- **WHEN** the learner opens `/glossario/bispo`
- **THEN** the glossary is shown with `Bispo` expanded and in view

#### Scenario: Legacy hash still opens the term
- **WHEN** the learner opens `/glossario#bispo`
- **THEN** the glossary is shown with `Bispo` expanded and in view

#### Scenario: Unknown term address
- **WHEN** the learner opens `/glossario/nao-existe`
- **THEN** the app shows the not-found screen

### Requirement: Header search leads to the search page
O cabeçalho SHALL ter um campo de busca com rótulo acessível, operável só pelo teclado, também no menu móvel. Ao enviar, SHALL levar a `/busca?q=<termo>`. A página `/busca` SHALL listar os resultados com tipo, título, trecho e link, e SHALL mostrar uma dica quando o termo for curto, um aviso quando nada casar, o total quando houver mais resultados do que os exibidos e o estado de falha padrão quando a API falhar.

#### Scenario: Submit from the header
- **WHEN** o leitor digita um termo no campo do cabeçalho e confirma com Enter
- **THEN** a SPA abre `/busca?q=<termo>` com os resultados

#### Scenario: No results
- **WHEN** nenhum conteúdo casa com o termo
- **THEN** a página informa que nada foi encontrado

#### Scenario: Short query
- **WHEN** o termo tem menos de 2 caracteres
- **THEN** a página mostra a dica de tamanho mínimo e não mostra erro

#### Scenario: Reload keeps the query
- **WHEN** o leitor recarrega `/busca?q=<termo>`
- **THEN** o campo e os resultados refletem o mesmo termo

### Requirement: Content pages offer a "Para aprofundar" block
The lesson page, the library entry page, the timeline event page, the prayer page, and the saint page SHALL show a block titled "Para aprofundar" listing the related items of the content, each as a link to its page with its kind and title, in the order the content declares. The block MUST NOT appear when the content has no related items.

#### Scenario: Lesson shows its related items
- **GIVEN** a lesson related to term `eucaristia` and event `concilio-de-trento`
- **WHEN** the learner opens the lesson
- **THEN** the "Para aprofundar" block lists both, each linking to its page

#### Scenario: Page without related items shows no block
- **GIVEN** an event with no related items
- **WHEN** the learner opens the event
- **THEN** no "Para aprofundar" block is shown

#### Scenario: Related prayer links to its page
- **GIVEN** a lesson related to prayer `pai-nosso`
- **WHEN** the learner opens the lesson
- **THEN** the block lists the prayer as a link to `/oracoes/pai-nosso`

#### Scenario: Saint links to its prayer
- **GIVEN** a saint related to prayer `ave-maria`
- **WHEN** the learner opens the saint
- **THEN** the block lists the prayer as a link to `/oracoes/ave-maria`
- **AND** a lesson related to saint `santa-clara` lists it as a link to `/santos/santa-clara`

### Requirement: Prayers are reachable from every screen
The local web app SHALL offer, on every screen, navigation to the prayers page.

#### Scenario: Header link opens the prayers page
- **GIVEN** the learner is on a lesson screen
- **WHEN** the learner uses the "Orações" link
- **THEN** the prayers page opens

### Requirement: Prayers page lists the prayers
The prayers page SHALL list every prayer with its title and summary, in alphabetical order, each linking to its screen. When there are no prayers, the page SHALL say so.

#### Scenario: Page lists prayers alphabetically
- **GIVEN** prayers `Salve Rainha` and `Ave-Maria`
- **WHEN** the learner opens the prayers page
- **THEN** `Ave-Maria` is listed before `Salve Rainha`, each with its summary and a link

#### Scenario: Empty page says so
- **GIVEN** a package with no prayers
- **WHEN** the learner opens the prayers page
- **THEN** the page says there are no prayers yet

### Requirement: Prayer screen shows the prayer
Opening a prayer SHALL show its title and its Markdown body with the line breaks of the text kept, with a way back to the prayers page. The Latin text SHALL appear, marked as Latin, only when the prayer has one, and the origin only when it has one. An unknown prayer SHALL show a not-found message.

#### Scenario: Prayer opens from the list
- **GIVEN** the prayers page lists `pai-nosso`
- **WHEN** the learner opens it
- **THEN** the screen shows its title and its text, one verse per line

#### Scenario: Latin and origin appear only when present
- **GIVEN** a prayer with a Latin text and an origin, and another with neither
- **WHEN** the learner opens each
- **THEN** the first shows a block marked as Latin and a block with the origin
- **AND** the second shows neither block, with no empty heading

#### Scenario: Unknown prayer shows not-found
- **WHEN** the learner opens `/oracoes/nao-existe`
- **THEN** the screen shows a not-found message and a way back to the prayers page

### Requirement: Saints are reachable from every screen
The local web app SHALL offer, on every screen, navigation to the saints page.

#### Scenario: Header link opens the saints page
- **GIVEN** the learner is on a lesson screen
- **WHEN** the learner uses the "Santos" link
- **THEN** the saints page opens

### Requirement: Saints page lists the saints and filters by name
The saints page SHALL list every saint with its title and summary, in alphabetical order, each linking to its screen, and SHALL offer a text field that narrows the list by name ignoring accents and letter case. When there are no saints, the page SHALL say so, and when the filter matches none, it SHALL say that no saint was found.

#### Scenario: Page lists saints alphabetically
- **GIVEN** saints `Santo Antônio` and `Santa Clara`
- **WHEN** the learner opens the saints page
- **THEN** `Santa Clara` is listed before `Santo Antônio`, each with its summary and a link

#### Scenario: Filter narrows the list by name
- **GIVEN** saints `Santo Agostinho` and `Santa Clara`
- **WHEN** the learner types `agostinho` in the field
- **THEN** only `Santo Agostinho` is listed

#### Scenario: Filter ignores accents
- **GIVEN** the saint `Santo Antônio`
- **WHEN** the learner types `antonio`
- **THEN** `Santo Antônio` is listed

#### Scenario: Filter with no match says so
- **GIVEN** saints listed
- **WHEN** the learner types a name that matches none
- **THEN** the page says no saint was found and shows no saint

#### Scenario: Empty page says so
- **GIVEN** a package with no saints
- **WHEN** the learner opens the saints page
- **THEN** the page says there are no saints yet

### Requirement: Saint screen shows the saint
Opening a saint SHALL show its title, the epoch when present, what the saint is known for, the patronage when present, the Markdown life, and a way back to the saints page. The tradition SHALL appear in its own block, titled as tradition, only when the saint has one. The works SHALL appear as a list of title and what each is about, and the associated prayer with its name and what it is, each only when present. An unknown saint SHALL show a not-found message.

#### Scenario: Saint opens from the list
- **GIVEN** the saints page lists `santo-agostinho`
- **WHEN** the learner opens it
- **THEN** the screen shows its title, what it is known for, and its life

#### Scenario: Tradition is a separate block
- **GIVEN** a saint with a tradition
- **WHEN** the learner opens it
- **THEN** the tradition appears in a block of its own, apart from the life

#### Scenario: Works and prayer are described, never reproduced
- **GIVEN** a saint with a work and an associated prayer
- **WHEN** the learner opens it
- **THEN** the screen shows the work's title with what it is about, and the prayer's name with what it is
- **AND** no text of the work or of the prayer is shown

#### Scenario: Missing optional parts leave no empty heading
- **GIVEN** a saint with no epoch, no patronage, no tradition, no works and no prayer
- **WHEN** the learner opens it
- **THEN** the screen shows none of those headings

#### Scenario: Unknown saint shows not-found
- **WHEN** the learner opens `/santos/nao-existe`
- **THEN** the screen shows a not-found message and a way back to the saints page

### Requirement: Devotions page and guided screen
The web app SHALL offer the page `/devocoes`, an alphabetical list of devotions with title and summary and loading, error and empty states, and the page `/devocoes/:devotionId`, showing the explanation, the editorial block and "Para aprofundar", with a header link "Devoções". The page MUST NOT offer a favorite toggle, "Reportar um problema", XP or progress.

#### Scenario: List opens a devotion
- **GIVEN** the devotion `terco` published
- **WHEN** the learner opens `/devocoes` and chooses it
- **THEN** the devotion page shows its title, explanation and editorial block

#### Scenario: Unknown devotion shows not-found
- **WHEN** the learner opens `/devocoes/inexistente`
- **THEN** a not-found message with a link back to the list is shown

### Requirement: Guided screen walks the devotion step by step
The devotion page SHALL offer a guide that shows one step at a time: the prayer text or instruction, the position (for example "Dezena 2 de 5, Ave-Maria 4 de 10"), and "Avançar" and "Voltar" controls. The guide SHALL start on the opening, run the decade once per mystery of the chosen group showing the mystery title and Bible reference, then the closing. "Voltar" on the first step and "Avançar" on the last SHALL be disabled, and the end SHALL offer to start again.

#### Scenario: Advance through a decade
- **GIVEN** the guide on the first step of a decade of the Rosary
- **WHEN** the learner advances ten times past the Ave-Marias
- **THEN** the guide shows the glory prayer, then the next mystery with its title and Bible reference

#### Scenario: Go back
- **GIVEN** the guide on the second step
- **WHEN** the learner chooses "Voltar"
- **THEN** the first step is shown and "Voltar" becomes disabled

#### Scenario: End offers a restart
- **GIVEN** the guide on the last step
- **WHEN** the learner looks at the controls
- **THEN** "Avançar" is disabled and "Recomeçar" is offered

### Requirement: Mystery group follows the weekday with a choice
When a devotion has groups, the guide SHALL preselect the group whose weekdays include today's weekday in the learner's time zone, and SHALL let the learner choose any other group before and during the guide. Changing the group SHALL restart the decade list from the opening.

#### Scenario: Group of the day is preselected
- **GIVEN** the Rosary and today is Thursday
- **WHEN** the guide opens
- **THEN** the group `luminosos` is selected

#### Scenario: Learner chooses another group
- **GIVEN** the guide with `luminosos` selected
- **WHEN** the learner chooses `dolorosos`
- **THEN** the guide restarts at the opening and its decades use the sorrowful mysteries

### Requirement: Guide is usable on a phone and by assistive technology
The guide SHALL work at 360 px width without horizontal scroll, keep "Avançar" and "Voltar" reachable with the thumb, be operable by keyboard alone, announce the position and the current step to screen readers when it changes, and keep contrast in light and dark mode. Nothing SHALL be stored: leaving the page loses the position.

#### Scenario: Keyboard-only use
- **GIVEN** the guide and no pointer
- **WHEN** the learner focuses "Avançar" and presses Enter
- **THEN** the next step is shown
- **AND** the new position is announced to a screen reader

### Requirement: Tab icon matches the app icon with PNG fallbacks
The web app SHALL use the same drawing as the Android launcher icon for the tab icon, and SHALL declare, besides `favicon.svg`, PNG versions of that drawing (32 px and a 180 px touch icon) for browsers that ignore SVG favicons.

#### Scenario: Head declares the icons
- **WHEN** a client requests `/`
- **THEN** the HTML declares `favicon.svg`, a 32 px PNG and a 180 px touch icon
- **AND** each file exists and is served

### Requirement: Virtues pages
The web app SHALL offer `/virtudes`, listing virtues under "Cardeais" and "Teologais" with loading, error and empty states, and `/virtudes/:virtueId`, with a header link "Virtudes". The detail SHALL show the teaching first, then a section labelled "Sugestões práticas" (practices, opposites, purpose of the week, examination questions), the related items and the editorial block. It MUST NOT offer marking, favorite, "Reportar um problema", XP or progress.

#### Scenario: Doctrine and suggestions are distinguishable
- **GIVEN** the learner on `/virtudes/prudencia`
- **WHEN** the page renders
- **THEN** the practical content appears under its own "Sugestões práticas" heading

#### Scenario: Unknown virtue
- **WHEN** the learner opens `/virtudes/inexistente`
- **THEN** a not-found message with a link to the list is shown

### Requirement: Capital sins pages
The web app SHALL offer a header link "Pecados capitais" to `/pecados-capitais`, a list of the seven in the traditional order with title, summary and loading, error and empty states, and a page per sin with explanation, temptation note, opposed virtue, daily-life examples, steps, examination questions, editorial block and "Para aprofundar". Pages MUST NOT offer favorite, report, XP or checkboxes.

#### Scenario: List opens a capital sin
- **WHEN** the learner opens `/pecados-capitais` and chooses "Inveja"
- **THEN** its page shows every part of the sin

#### Scenario: Unknown capital sin
- **WHEN** the learner opens `/pecados-capitais/nao-existe`
- **THEN** a not-found message is shown with a way back to the list

#### Scenario: Way to Confession and prayer
- **WHEN** the learner reads a shipped capital sin
- **THEN** there is a link to the lesson on Penance and Reconciliation and one to the Ato de Contrição
