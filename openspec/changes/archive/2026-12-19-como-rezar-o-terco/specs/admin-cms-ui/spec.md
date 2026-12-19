# Spec Delta

## ADDED Requirements

### Requirement: Admin edits devotions
The admin SHALL list, create and edit devotions with a form for the common fields, editable lists for the steps of the opening, decade and closing, and the groups with weekdays and mysteries. Saving, review and publishing follow the flow of other content.

#### Scenario: Create a devotion and add a step
- **GIVEN** an admin on the new devotion screen
- **WHEN** they fill the required fields, add an opening step with prayer `pai-nosso` and save
- **THEN** the devotion appears in the devotions list with its state

### Requirement: Devotion step names an existing prayer
In the devotion form a prayer step SHALL be chosen from the prayers of the package, with a number of repetitions, or be an instruction. A step naming an unknown prayer SHALL be reported as a publish pendency.

#### Scenario: Unknown prayer blocks publishing
- **GIVEN** a devotion with a step naming prayer `inexistente`
- **WHEN** the admin tries to publish
- **THEN** the pendency names the step and the prayer
