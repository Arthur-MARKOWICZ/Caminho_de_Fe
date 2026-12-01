# Spec Delta

## ADDED Requirements

### Requirement: Home shows the catalog of trails
When the learner opens the application, the local web app SHALL show the trails from the catalog obtained through the Content Runtime, instead of opening a single hardcoded lesson.

#### Scenario: Trails appear on the home screen
- **GIVEN** the Content Runtime exposes a catalog with at least one trail
- **WHEN** the learner opens the application in the browser
- **THEN** at least one trail title is visible
- **AND** a lesson body is not the only content of the home screen

### Requirement: Learner navigates from trail to lesson
The local web app SHALL let the learner move from a trail to its courses, from a course to its modules, and from a module to its lessons, and SHALL open the selected lesson.

#### Scenario: Trail to lesson path
- **GIVEN** the catalog contains a trail, a course, a module, and a lesson
- **WHEN** the learner selects that trail, then that course, then that module, then that lesson
- **THEN** the lesson title is visible
- **AND** the lesson body is visible as readable content (not as raw package file paths)

### Requirement: Navigation does not require a single linear path
The local web app MUST allow the learner to open any lesson listed in the catalog without completing another lesson first.

#### Scenario: Any listed lesson can be opened
- **GIVEN** the catalog lists two lessons
- **WHEN** the learner opens the second listed lesson without opening the first
- **THEN** that second lesson is displayed
- **AND** the app does not require the first lesson to have been completed

## MODIFIED Requirements

### Requirement: First lesson is displayed in the browser
The local web app SHALL display the title and body of a lesson obtained from the Content Runtime when the learner opens that lesson from the catalog.

#### Scenario: Lesson from the runtime appears in the UI
- **GIVEN** the Content Runtime exposes a lesson with a title and a body
- **AND** that lesson is listed in the catalog
- **WHEN** the learner opens that lesson from the catalog
- **THEN** the lesson title is visible
- **AND** the lesson body is visible as readable content (not as raw package file paths)
