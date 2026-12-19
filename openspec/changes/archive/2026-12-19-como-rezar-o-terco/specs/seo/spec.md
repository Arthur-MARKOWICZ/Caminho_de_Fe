# Spec Delta

## ADDED Requirements

### Requirement: Devotion routes carry their own metadata
For `/devocoes` and `/devocoes/<id>` the server SHALL return in the initial HTML a `<title>`, `description`, `canonical`, `og:title`, `og:description` and `og:url`; for a devotion, the title and summary of the devotion and `og:type` `article`. Unknown devotions SHALL answer 404 with the default metadata, and published devotions SHALL be listed in `sitemap.xml`.

#### Scenario: Devotion metadata
- **GIVEN** the devotion `terco` published with title and summary
- **WHEN** a client requests `/devocoes/terco`
- **THEN** the `<title>` contains the title of the devotion
- **AND** `og:description` is derived from the summary
- **AND** `og:type` is `article`

#### Scenario: Unknown devotion has not-found status
- **WHEN** a client requests `/devocoes/inexistente`
- **THEN** the status is 404 with the default metadata

#### Scenario: Sitemap lists devotions
- **WHEN** a client requests `/sitemap.xml`
- **THEN** it lists `/devocoes` and `/devocoes/terco`
