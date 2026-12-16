# Spec Delta

## MODIFIED Requirements

### Requirement: Bottom-bar navigation shell
The app SHALL show a bottom bar with Início, Busca, Revisar, Biblioteca and Favoritos, each with its own back stack for deeper screens. Glossary, timeline, prayers and account are reachable from Início and Biblioteca. Every bar destination SHALL open a real screen; the app MUST NOT show an "em breve" placeholder.

#### Scenario: Switching tabs
- **WHEN** the user taps a bar item
- **THEN** that destination opens and the bar stays visible

#### Scenario: Tab keeps its stack
- **GIVEN** the user opened a lesson from Biblioteca and switched to Busca
- **WHEN** the user returns to Biblioteca
- **THEN** the lesson screen is still on top of that tab's stack

#### Scenario: No placeholders
- **WHEN** each of the five bar destinations is opened
- **THEN** none shows an "em breve" screen

### Requirement: Home secondary blocks and placeholders
For signed-in users the Home screen SHALL show the "lições para revisar" strip when there are quizzes to review, and the footer with review and favorites counts. The trails list SHALL show completed/total lessons and mark the current trail. Each entry SHALL open its real screen: a trail opens the trail screen, the continue block opens the lesson, the review strip opens Revisar, and the footer counts open Revisar and Favoritos.

#### Scenario: Learner with quizzes to review
- **GIVEN** a learner with a quiz that needs review
- **WHEN** Home loads
- **THEN** the "lições para revisar" strip and the footer counts appear

#### Scenario: Entry to a later screen
- **WHEN** the user taps a trail, the continue block or the review strip
- **THEN** the trail screen, the lesson and Revisar open respectively

## ADDED Requirements

### Requirement: Web-to-Android parity checklist
`docs/paridade-web-android.md` SHALL list every learner route of the web with the Android screen that covers it, or the recorded exception (admin, privacidade). A web route with no entry in the checklist MUST be treated as a parity gap.

#### Scenario: Route inventory
- **WHEN** the web learner routes are compared with the checklist
- **THEN** each route has an Android screen or an exception
