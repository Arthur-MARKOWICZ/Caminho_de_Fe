# Spec Delta

## ADDED Requirements

### Requirement: Runtime exposes the catalog from the package
Given a valid content package, the Content Runtime SHALL expose the catalog tree (trails, courses, modules, and the lessons they list) to the application.

#### Scenario: Fixture yields a visible catalog
- **GIVEN** a content package fixture that contains a catalog tree and lessons
- **WHEN** the Content Runtime loads that package
- **THEN** the catalog is visible through the runtime seam
- **AND** the exposed catalog includes at least one trail, one course, one module, and one lesson

### Requirement: Catalog listing preserves package order
The Content Runtime SHALL expose trails, courses, modules, and lessons in the order declared in the content package.

#### Scenario: Authored order is visible in the catalog
- **GIVEN** a content package fixture whose catalog lists two lessons in a defined order
- **WHEN** the Content Runtime exposes that catalog
- **THEN** those lessons appear in the same order as in the package

### Requirement: Application obtains the catalog through the runtime
Application clients MUST obtain the catalog from the Content Runtime. They MUST NOT parse the versioned catalog files themselves.

#### Scenario: Catalog reaches the app through the runtime
- **GIVEN** a content package with a catalog tree
- **WHEN** the application requests the catalog
- **THEN** the Content Runtime loads the catalog from the package
- **AND** the application receives the catalog from the runtime rather than from direct package file access

### Requirement: Catalog does not hide existing lessons
Exposing the catalog MUST NOT prevent the application from obtaining a listed lesson's identifier, title, and Markdown body through the runtime.

#### Scenario: Listed lesson remains loadable
- **GIVEN** a loaded content package whose catalog lists the fixture lesson
- **WHEN** the application requests that lesson
- **THEN** the Content Runtime returns the lesson
- **AND** the payload includes its identifier, title, and Markdown body

### Requirement: Catalog that points at a missing lesson is a distinguishable failure
When the catalog lists a lesson identifier that is not in the loaded package, the Content Runtime SHALL fail in a way the application can distinguish from a successful catalog. It MUST NOT present a catalog that contains that missing lesson as a successful result.

#### Scenario: Catalog references an unknown lesson
- **GIVEN** a content package whose catalog lists identifier `unknown-lesson`
- **AND** the package has no lesson with that identifier
- **WHEN** the Content Runtime loads that package
- **THEN** it reports a failure
- **AND** that failure is distinguishable from a successful catalog payload
