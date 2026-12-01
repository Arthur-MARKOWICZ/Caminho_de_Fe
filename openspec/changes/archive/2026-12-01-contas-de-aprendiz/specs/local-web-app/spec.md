## ADDED Requirements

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
