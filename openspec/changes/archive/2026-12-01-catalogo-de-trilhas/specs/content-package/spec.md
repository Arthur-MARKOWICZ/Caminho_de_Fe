# Spec Delta

## ADDED Requirements

### Requirement: Package declares the catalog tree
The content package SHALL declare an educational catalog with the hierarchy trail → course → module → lesson, stored as versioned files in the repository.

#### Scenario: Catalog tree is present in the package
- **GIVEN** a clone of the repository
- **WHEN** the content package is inspected
- **THEN** at least one trail is present
- **AND** that trail contains at least one course
- **AND** that course contains at least one module
- **AND** that module lists at least one lesson

### Requirement: Catalog nodes have identity and title
Each trail, course, and module in the catalog SHALL provide a stable identifier and a human-readable title.

#### Scenario: Catalog entries can be listed by id and title
- **GIVEN** the catalog in the content package
- **WHEN** a trail, a course, and a module are read from the package
- **THEN** each has a stable identifier
- **AND** each has a non-empty title

### Requirement: Catalog points at versioned lessons
Lessons listed in the catalog MUST refer to the versioned lesson files already in the package. The catalog MUST NOT duplicate the lesson Markdown body.

#### Scenario: Catalog lesson matches a package lesson file
- **GIVEN** a lesson listed in the catalog
- **WHEN** that lesson is read from the package
- **THEN** it is the same lesson identified by the catalog entry
- **AND** its Markdown body comes from the lesson file, not from the catalog index

### Requirement: Existing lesson files remain valid
Adding the catalog MUST NOT require renaming, splitting, or converting existing lesson Markdown files. Those files SHALL remain valid lesson sources.

#### Scenario: Fixture lesson file still belongs to the package
- **GIVEN** the existing fixture lesson file in the package
- **WHEN** the catalog is added
- **THEN** that lesson file remains a valid lesson in the package
- **AND** it can be referenced from the catalog

### Requirement: Catalog package does not require later domains
The content package MUST be valid with catalog and lessons alone. It MUST NOT require quizzes, glossary, timeline, or library entries in order to expose the catalog.

#### Scenario: Catalog loads without quiz or library files
- **GIVEN** a content package that contains the catalog tree and lessons
- **AND** that package has no quiz, glossary, timeline, or library files
- **WHEN** the package is used as the source of truth
- **THEN** the catalog tree remains available
- **AND** listed lessons remain available
