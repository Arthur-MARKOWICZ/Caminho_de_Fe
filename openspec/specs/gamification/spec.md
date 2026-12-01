# gamification Specification

## Purpose

Define a gamificação fina do MVP: pontos de experiência (XP) e níveis ganhos de forma determinística apenas por ações educacionais, registrados neste aparelho, sem atribuir valor espiritual à pontuação.

## Requirements

### Requirement: Completing a lesson awards 30 XP once
When a lesson becomes completed, by the manual control or by a passing quiz attempt, the system SHALL award 30 XP for that lesson. A lesson SHALL award this XP at most once, even when its completion is repeated.

#### Scenario: Manual completion
- **GIVEN** a lesson without a quiz that is not completed and a total of 0 XP
- **WHEN** the learner completes it
- **THEN** the total is 30 XP

#### Scenario: Repeated completion
- **GIVEN** a completed lesson that already awarded its 30 XP
- **WHEN** the learner completes it again
- **THEN** the total XP is unchanged

### Requirement: A quiz attempt's score is a whole percentage
The score of a quiz attempt SHALL be 100 × correct ÷ total, rounded to the nearest whole number with halves rounded up.

#### Scenario: Two of three
- **WHEN** an attempt answers 2 of 3 questions correctly
- **THEN** its score is 67

#### Scenario: One of two
- **WHEN** an attempt answers 1 of 2 questions correctly
- **THEN** its score is 50

### Requirement: A quiz attempt awards the improvement over the best previous score
Each quiz attempt SHALL award XP equal to its score minus the best score of earlier attempts of that quiz, or its score when there are none, and 0 when that difference is not positive. Failing attempts SHALL earn XP by the same rule. A quiz SHALL award at most 100 XP in total.

#### Scenario: Improving across attempts
- **GIVEN** a quiz with no attempts
- **WHEN** the learner submits attempts scoring 50, 67, 100, and 100 in that order
- **THEN** those attempts award 50, 17, 33, and 0 XP
- **AND** the quiz has awarded 100 XP in total

#### Scenario: Worse attempt earns nothing
- **GIVEN** a quiz whose best score is 67
- **WHEN** the learner submits an attempt scoring 50
- **THEN** that attempt awards 0 XP

### Requirement: A passing attempt also awards its lesson's XP
When a passing attempt completes its lesson for the first time, the same submission SHALL award both the attempt's XP and the lesson's 30 XP.

#### Scenario: First pass with a perfect score
- **GIVEN** a lesson with a quiz, no attempts, and a total of 0 XP
- **WHEN** the learner submits a perfect passing attempt
- **THEN** that submission awards 130 XP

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

### Requirement: Level is derived from total XP
The learner's level SHALL be the greatest n ≥ 1 for which total XP ≥ 50 × n × (n − 1). The system SHALL expose the total, the level, the XP at which the current level starts, and the XP at which the next level starts.

#### Scenario: Thresholds
- **WHEN** the total XP is 0, 99, 100, 299, 300, or 1000
- **THEN** the level is 1, 1, 2, 2, 3, or 5 respectively

#### Scenario: Next level threshold
- **GIVEN** a total of 130 XP
- **WHEN** progress is read
- **THEN** the level is 2, the current level starts at 100 XP, and the next level starts at 300 XP

### Requirement: XP comes only from educational progress
XP SHALL be awarded only for lesson completions and quiz attempts. Opening content, favoriting, recording last activity, or time spent MUST NOT award XP.

#### Scenario: Favoriting awards nothing
- **GIVEN** a total of 30 XP
- **WHEN** the learner favorites a library entry and opens a lesson
- **THEN** the total is 30 XP
