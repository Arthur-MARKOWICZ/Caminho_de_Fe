# Spec Delta

## ADDED Requirements

### Requirement: Virtue routes have metadata and sitemap entries
The server SHALL give `/virtudes` default metadata and `/virtudes/<id>` metadata derived from the virtue (title, summary, canonical, `og:type=article`) in the initial HTML. An unknown id SHALL answer 404 with default metadata. `sitemap.xml` SHALL list `/virtudes` and each virtue.

#### Scenario: Virtue metadata
- **WHEN** a client requests `/virtudes/prudencia`
- **THEN** the `<title>` contains its title and `og:type` is `article`

#### Scenario: Unknown virtue
- **WHEN** a client requests `/virtudes/nao-existe`
- **THEN** the status is 404 with default metadata
