# Spec Delta

## Purpose

Define o Content Runtime como seam único entre o pacote de conteúdo versionado e o aplicativo de aprendizado; neste recorte, carregar e expor uma lição a partir de uma fixture.

## ADDED Requirements

### Requirement: Runtime is the only reader of the content package
The Content Runtime SHALL be the only component that reads the versioned content package. Application clients MUST obtain lesson content from the runtime, not by parsing package files themselves.

#### Scenario: Lesson content reaches the app through the runtime
- **GIVEN** a content package with a fixture lesson
- **WHEN** the application requests that lesson
- **THEN** the Content Runtime loads the lesson from the package
- **AND** the application receives the lesson from the runtime rather than from direct package file access

### Requirement: Runtime exposes the fixture lesson
Given a valid content package, the Content Runtime SHALL expose the fixture lesson's stable identifier, title, and Markdown body to the application.

#### Scenario: Fixture yields a visible lesson
- **GIVEN** a content package fixture that contains one valid lesson
- **WHEN** the Content Runtime loads that package
- **THEN** the fixture lesson is visible through the runtime seam
- **AND** the exposed lesson includes its identifier, title, and Markdown body

### Requirement: Runtime works without a remote backend
The Content Runtime SHALL load the fixture lesson from the local content package without requiring a remote server or hosted content service.

#### Scenario: Local package is enough to load the lesson
- **GIVEN** the local content package is present
- **AND** no remote backend is available
- **WHEN** the Content Runtime is asked for the fixture lesson
- **THEN** it returns the lesson from the local package

### Requirement: Missing lesson is a distinguishable failure
When the requested lesson is not in the loaded package, the Content Runtime SHALL fail in a way the application can distinguish from a successful load. It MUST NOT present an empty or placeholder lesson as a successful result.

#### Scenario: Unknown lesson identifier
- **GIVEN** a loaded content package that does not contain identifier `unknown-lesson`
- **WHEN** the application requests the lesson `unknown-lesson`
- **THEN** the Content Runtime reports a failure
- **AND** that failure is distinguishable from a successful lesson payload
