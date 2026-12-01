## MODIFIED Requirements

### Requirement: XP awards are recorded permanently on this device
Every XP award SHALL be recorded on the learner's account with its source and time, so the total remains after the application reloads and on any device. Recorded awards MUST NOT change or be removed when package files change, so the total never decreases. XP SHALL be counted per account: the same lesson SHALL award its XP once to each account that completes it, and a new account SHALL start at 0 XP.

#### Scenario: Total survives reload
- **GIVEN** the signed-in learner has 80 XP
- **WHEN** the application reloads from the learner store
- **THEN** the total is 80 XP

#### Scenario: Second account earns XP for the same lesson
- **GIVEN** account A completed a lesson and earned its XP
- **WHEN** account B completes the same lesson
- **THEN** account B earns the same XP and account A's total is unchanged

#### Scenario: New account starts at zero
- **WHEN** a visitor registers
- **THEN** the account's total XP is 0

#### Scenario: Removed lesson keeps its XP
- **GIVEN** a completed lesson that awarded 30 XP
- **WHEN** the lesson is removed from the package and the application reloads
- **THEN** the total XP is unchanged
