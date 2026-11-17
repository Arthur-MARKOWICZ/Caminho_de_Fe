# Spec Delta

## ADDED Requirements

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
