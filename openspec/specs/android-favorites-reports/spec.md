# android-favorites-reports Specification

## Purpose
Define Favoritos, o botão de favoritar, o reporte de problemas de conteúdo e o atalho de Privacidade no app Android, com o mesmo comportamento da web.

## Requirements

### Requirement: Favorites tab
The Favoritos tab SHALL list the signed-in learner's favorites grouped by Lições, Biblioteca, Glossário and Linha do tempo, each opening its screen. Items no longer in the content SHALL appear as "Indisponível: este item saiu do conteúdo" and lessons outside the catalog as "Lição fora do catálogo". An empty list SHALL explain how to favorite, and visitors SHALL see "Entre para guardar seus favoritos."

#### Scenario: Learner with favorites
- **GIVEN** a learner who favorited a lesson and a glossary term
- **WHEN** Favoritos opens
- **THEN** both are listed under their groups and open their screens

#### Scenario: Removed item
- **GIVEN** a favorite whose content was removed
- **WHEN** Favoritos opens
- **THEN** it shows "Indisponível: este item saiu do conteúdo" and does not open a screen

#### Scenario: Visitor
- **WHEN** a visitor opens Favoritos
- **THEN** the sign-in invite is shown

### Requirement: Favorite toggle on content screens
Lesson, library entry, glossary term and timeline event screens SHALL show a favorite toggle that reflects the current state, adds or removes the favorite on tap, and updates the Favoritos list and Início footer count. Visitors SHALL see "Entre para favoritar" leading to sign in.

#### Scenario: Favorite a lesson
- **GIVEN** a signed-in learner on a lesson
- **WHEN** the learner taps the toggle
- **THEN** the lesson is saved as a favorite and the toggle shows the pressed state

#### Scenario: Toggle fails
- **GIVEN** the request fails
- **WHEN** the learner taps the toggle
- **THEN** the previous state is kept and an error message is shown

### Requirement: Report a problem
Lesson, quiz, library entry, glossary term and timeline event screens SHALL offer "Reportar um problema" opening a form with the problem type (Erro doutrinário, Erro histórico, Erro de digitação, Outro problema), a message up to 2000 characters and an optional return e-mail, available to visitors too. A successful send SHALL close the form and confirm "Reporte enviado. Obrigado!"; server validation errors SHALL show the same pt-BR messages as the web.

#### Scenario: Visitor sends a report
- **WHEN** a visitor fills the form and sends
- **THEN** the report is accepted and the confirmation appears

#### Scenario: Message too long
- **WHEN** the server rejects the report with 400
- **THEN** "Confira o texto (até 2000 caracteres) e o e-mail e tente de novo." appears and the form stays open

### Requirement: Privacy link
The app SHALL offer "Privacidade" (in the account screen and Início footer) that opens the site's `/privacidade` page in the browser, with no native privacy screen.

#### Scenario: Open privacy
- **WHEN** the user taps "Privacidade"
- **THEN** the browser opens the `/privacidade` page of the configured site
