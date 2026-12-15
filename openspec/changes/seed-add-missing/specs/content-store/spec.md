# Spec Delta

## MODIFIED Requirements

### Requirement: Seed imports a package into an empty content store
The `content seed` command SHALL validate a content package directory with the package rules and import every document as an item with one published version. It MUST refuse to run when the database already has content items, unless `--replace` or `--add-missing` is given, and MUST NOT write anything when the package is invalid.

#### Scenario: Seed into an empty database
- **GIVEN** a valid package and a database with no content items
- **WHEN** `content seed` runs
- **THEN** every document becomes an item with one published version

#### Scenario: Seed refuses a database with content
- **GIVEN** a database that already has content items
- **WHEN** `content seed` runs without `--replace` or `--add-missing`
- **THEN** it exits with a non-zero status and the content is unchanged

#### Scenario: Invalid package is not imported
- **GIVEN** a package where a lesson references a missing quiz
- **WHEN** `content seed` runs
- **THEN** it exits with a non-zero status naming the problem
- **AND** no content item is written

## ADDED Requirements

### Requirement: Seed with add-missing imports only documents the store lacks
`content seed --add-missing` SHALL validate the package and, in one transaction, create and publish an item for each document whose path has no item in the database. It MUST NOT change, republish, or unpublish any existing item, whatever its state or text. It SHALL report how many items were added and how many already existed, and MUST NOT be combined with `--replace`.

#### Scenario: Only new documents are added
- **GIVEN** a seeded database
- **AND** a package with every earlier document plus a new prayer
- **WHEN** `content seed --add-missing` runs
- **THEN** the prayer becomes an item with one published version
- **AND** every other item keeps its versions and state

#### Scenario: Edited and unpublished items are left alone
- **GIVEN** a lesson whose published text was edited in the admin and differs from the package
- **AND** a glossary term unpublished in the admin
- **WHEN** `content seed --add-missing` runs
- **THEN** the lesson keeps its edited published version
- **AND** the term stays unpublished

#### Scenario: Items missing from the package are not unpublished
- **GIVEN** a published item that has no document in the package
- **WHEN** `content seed --add-missing` runs
- **THEN** that item stays published

#### Scenario: Running it twice changes nothing
- **GIVEN** a database just updated by `content seed --add-missing`
- **WHEN** it runs again with the same package
- **THEN** no item is added and the report says every document already existed

#### Scenario: Empty database acts as the first seed
- **GIVEN** a database with no content items
- **WHEN** `content seed --add-missing` runs with a valid package
- **THEN** every document becomes an item with one published version

#### Scenario: Result that breaks a package rule is not written
- **GIVEN** a package whose new lesson relates to a glossary term that the database does not have published
- **WHEN** `content seed --add-missing` runs
- **THEN** it exits with a non-zero status naming the problem
- **AND** no content item is written

#### Scenario: Combining both flags is refused
- **WHEN** `content seed --add-missing --replace` runs
- **THEN** it exits with a non-zero status and writes nothing

### Requirement: Production deploy imports new package documents before the new version starts
The production deploy SHALL run `content seed --add-missing` with the image being deployed, after pulling it and before starting the new containers. When that import fails, the deploy MUST stop before any running container is replaced.

#### Scenario: New document reaches production with the deploy
- **GIVEN** a merged change that adds a document to the content package
- **WHEN** the deploy runs
- **THEN** the import adds that document before the new version starts
- **AND** the new version serves it

#### Scenario: Failed import stops the deploy
- **GIVEN** an import that exits with a non-zero status
- **WHEN** the deploy runs
- **THEN** the deploy fails
- **AND** the containers that were running keep running
