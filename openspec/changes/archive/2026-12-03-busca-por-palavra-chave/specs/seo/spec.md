# Spec Delta

## ADDED Requirements

### Requirement: Search results page is not crawled
O `robots.txt` SHALL bloquear `/busca`, e o `sitemap.xml` SHALL omitir `/busca`.

#### Scenario: Robots blocks search
- **WHEN** um cliente pede `/robots.txt`
- **THEN** a resposta inclui `Disallow: /busca`
