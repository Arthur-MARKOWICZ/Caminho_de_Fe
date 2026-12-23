# related-content Specification

## Purpose
Liga lições, entradas da biblioteca e eventos da linha do tempo a termos do glossário, verbetes e eventos do mesmo assunto, para o leitor continuar explorando a partir de onde está.

## Requirements

### Requirement: Content may declare related items
A lesson, a library entry, a timeline event, a prayer, and a saint SHALL accept an optional list of related items. Each item SHALL name its kind (`glossary`, `library`, `timeline`, `prayer`, or `saint`) and the identifier of an item of that kind. The relation SHALL hold only for the file that declares it.

#### Scenario: Declared relations are kept in file order
- **GIVEN** a lesson that declares `glossary:eucaristia` then `timeline:concilio-de-trento`
- **WHEN** the package is loaded
- **THEN** the lesson has those two related items in that order

#### Scenario: Content without the list stays valid
- **GIVEN** a lesson, an entry, an event, a prayer, and a saint with no related items
- **WHEN** the package is loaded
- **THEN** the package loads
- **AND** each has an empty related list

#### Scenario: The relation is not mirrored
- **GIVEN** a lesson that declares `glossary:eucaristia`
- **WHEN** the term `eucaristia` is read
- **THEN** it does not list the lesson as related

#### Scenario: A lesson can point to a prayer
- **GIVEN** a lesson that declares `prayer:credo`
- **WHEN** the package is loaded
- **THEN** the lesson has that related item
- **AND** the prayer `credo` does not list the lesson as related

#### Scenario: A saint can point to a prayer and an event
- **GIVEN** a saint that declares `prayer:ave-maria` then `timeline:concilio-de-trento`
- **WHEN** the package is loaded
- **THEN** the saint has those two related items in that order

#### Scenario: A lesson can point to a saint
- **GIVEN** a lesson that declares `saint:sao-francisco-de-assis`
- **WHEN** the package is loaded
- **THEN** the lesson has that related item
- **AND** the saint does not list the lesson as related

### Requirement: Inconsistent related items fail to load
Loading MUST fail when a related item names a missing item, has a kind other than `glossary`, `library`, `timeline`, `prayer`, or `saint`, is not in the `kind:id` form, or repeats within the same file. The failure SHALL identify the file, the field `relacionados`, and a stable broken-reference code.

#### Scenario: Missing target fails
- **GIVEN** a lesson that declares `glossary:inexistente`
- **AND** no glossary term `inexistente`
- **WHEN** the package is loaded
- **THEN** loading fails as a broken reference on `relacionados` of that lesson

#### Scenario: Missing prayer fails
- **GIVEN** a library entry that declares `prayer:inexistente`
- **AND** no prayer `inexistente`
- **WHEN** the package is loaded
- **THEN** loading fails as a broken reference on `relacionados` of that entry

#### Scenario: Missing saint fails
- **GIVEN** a lesson that declares `saint:inexistente`
- **AND** no saint `inexistente`
- **WHEN** the package is loaded
- **THEN** loading fails as a broken reference on `relacionados` of that lesson

#### Scenario: Lesson as target fails
- **GIVEN** an event that declares `lesson:eucaristia`
- **WHEN** the package is loaded
- **THEN** loading fails as an invalid related kind

#### Scenario: Repeated item fails
- **GIVEN** an entry that declares `glossary:graca` twice
- **WHEN** the package is loaded
- **THEN** loading fails as a repeated related item

#### Scenario: Reload keeps the previous content on failure
- **GIVEN** a running runtime
- **WHEN** a reload finds a missing related target
- **THEN** the reload fails
- **AND** the runtime keeps serving the previous content

### Requirement: Runtime exposes related items resolved
The Content Runtime SHALL expose, with each lesson, library entry, timeline event, prayer, and saint, its related items in file order, each with kind, identifier, title, and the path of its page in the web app. Related items are educational content and MUST NOT carry learner state.

#### Scenario: Related items carry title and path
- **GIVEN** a lesson related to term `eucaristia` titled `Eucaristia`
- **WHEN** the lesson is read
- **THEN** its related list has kind `glossary`, id `eucaristia`, title `Eucaristia`, and path `/glossario/eucaristia`

#### Scenario: Prayer item carries its page path
- **GIVEN** a lesson related to prayer `pai-nosso` titled `Pai-Nosso`
- **WHEN** the lesson is read
- **THEN** its related list has kind `prayer`, id `pai-nosso`, title `Pai-Nosso`, and path `/oracoes/pai-nosso`

#### Scenario: Saint item carries its page path
- **GIVEN** a lesson related to saint `santa-clara` titled `Santa Clara`
- **WHEN** the lesson is read
- **THEN** its related list has kind `saint`, id `santa-clara`, title `Santa Clara`, and path `/santos/santa-clara`

#### Scenario: No related items reads as an empty list
- **GIVEN** an event with no related items
- **WHEN** the event is read
- **THEN** its related list is empty

### Requirement: A virtue declares related items
A virtue SHALL accept the same optional related items as other content, with the same resolution and failure rules. The relation is not mirrored, and a virtue is not itself a related-item target.

#### Scenario: Virtue points to a saint and a prayer
- **GIVEN** a virtue declaring `saint:sao-jose` then `prayer:pai-nosso`
- **WHEN** it is read
- **THEN** both are listed in that order with title and path

#### Scenario: Missing target fails
- **GIVEN** a virtue declaring `saint:inexistente`
- **WHEN** the package is loaded
- **THEN** loading fails as a broken reference on `relacionados` of that virtue
