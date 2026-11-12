# Spec Delta

## Purpose

Define o pacote editorial versionado como fonte da verdade do conteúdo educacional; neste recorte, o subconjunto mínimo para uma lição fixture no repositório.

## ADDED Requirements

### Requirement: Package contains at least one versioned lesson
The content package SHALL include at least one lesson stored as versioned files in the repository, without requiring an online CMS.

#### Scenario: Fixture lesson exists in the repository
- **GIVEN** a clone of the repository
- **WHEN** the content package is inspected
- **THEN** at least one lesson is present as versioned files
- **AND** that lesson can be edited by changing those files

### Requirement: Lesson has identity, title, and Markdown body
Each lesson in the package SHALL provide a stable identifier, a human-readable title, and a Markdown body that is the source of truth for the text the learner reads.

#### Scenario: Fixture lesson exposes the fields needed to display it
- **GIVEN** the fixture lesson in the content package
- **WHEN** the lesson is read from the package
- **THEN** it has a stable identifier
- **AND** it has a non-empty title
- **AND** it has a non-empty Markdown body

### Requirement: Package subset for this change stays at one lesson
The content package for this change MUST be valid with a single lesson and MUST NOT require trails, courses, modules, quizzes, glossary, timeline, or library entries in order to load that lesson.

#### Scenario: Single-lesson package is sufficient
- **GIVEN** a content package that contains only the fixture lesson
- **WHEN** the package is used as the source of truth
- **THEN** the fixture lesson remains available
- **AND** missing catalog, quiz, or library files do not make the lesson unloadable
