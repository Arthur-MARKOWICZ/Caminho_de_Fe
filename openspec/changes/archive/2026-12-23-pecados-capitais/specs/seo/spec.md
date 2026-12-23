# Spec Delta

## ADDED Requirements

### Requirement: Capital sin routes carry their own metadata
For `/pecados-capitais` and `/pecados-capitais/<id>` the server SHALL return in the initial HTML a `<title>`, `description`, `canonical`, `og:title`, `og:description` and `og:url`; for a capital sin, its title and summary and `og:type` `article`. Unknown ones SHALL answer 404 with the default metadata, and published ones SHALL be listed in `sitemap.xml`.

#### Scenario: Capital sin metadata
- **WHEN** a client requests `/pecados-capitais/inveja`
- **THEN** the `<title>` contains its title and `og:type` is `article`
- **AND** `sitemap.xml` lists that address

#### Scenario: Unknown capital sin
- **WHEN** a client requests `/pecados-capitais/nao-existe`
- **THEN** the status is 404 with the default metadata
