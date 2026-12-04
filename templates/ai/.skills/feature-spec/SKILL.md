---
name: feature-spec
description: Interactively define a feature specification, referencing the project spec. Creates feature-specific spec files under docs/features/. Step 1 of the feature development flow.
input: user answers (interactive), docs/project-spec.md (optional, for context)
output: docs/features/<feature-name>-spec.md
---

# Feature Specification

This skill creates a feature specification that references the global project
specification. The project spec (`docs/project-spec.md`) provides the global
context (language, database, conventions), while the feature spec focuses on the
specific feature requirements.

## When to use

- When adding a new feature to an existing project
- When updating an existing feature
- When the project already has a `docs/project-spec.md` from the project setup

## Workflow

### 1. Check for project spec

First, check if `docs/project-spec.md` exists. If it does, read it to extract:
- Project name
- Language
- Database
- Framework
- Conventions (practice skills, clean architecture, etc.)

If `docs/project-spec.md` doesn't exist, warn the user and ask them to create
it first using the `project-spec` skill, or provide the project context manually.

### 2. Ask feature-specific questions

Ask the user about the feature, batching related questions:

- **Feature name**: Short identifier (e.g., `user-authentication`, `payment-processing`)
- **Feature description**: What this feature does and why it's needed
- **User stories**: Who uses this feature and what they can do with it
- **Acceptance criteria**: What must be true for this feature to be considered complete
- **Dependencies**: Other features, services, or external systems this feature depends on
- **Technical requirements**: Specific libraries, APIs, or technologies needed
- **Data requirements**: New database tables, fields, or data migrations needed
- **Security considerations**: Authentication, authorization, data privacy needs
- **Performance requirements**: Expected load, latency, throughput
- **Error handling**: How errors should be handled and communicated
- **Testing strategy**: How this feature will be tested (unit, integration, E2E)

### 3. Write the feature spec

Create `docs/features/<feature-name>-spec.md` with a structured format:

```markdown
# Feature: <feature-name>

## Overview
<feature description>

## Context
- **Project**: <project name from project-spec>
- **Language**: <language from project-spec>
- **Database**: <database from project-spec>
- **Framework**: <framework from project-spec>

## User Stories
- As a <role>, I want to <action> so that <benefit>
- ...

## Acceptance Criteria
- [ ] Criterion 1
- [ ] Criterion 2
- ...

## Technical Requirements
- Libraries: <list>
- APIs: <list>
- External services: <list>

## Data Requirements
- New tables: <list>
- Schema changes: <description>
- Migrations: <yes/no>

## Dependencies
- Other features: <list>
- Services: <list>

## Security
- Authentication: <requirements>
- Authorization: <requirements>
- Data privacy: <requirements>

## Performance
- Expected load: <description>
- Latency requirements: <description>
- Throughput: <description>

## Error Handling
- Error scenarios: <list>
- Error messages: <description>
- Recovery: <description>

## Testing
- Unit tests: <description>
- Integration tests: <description>
- E2E tests: <description>
```

### 4. Reference the project spec

The feature spec should explicitly reference the project spec for global context:
```markdown
See [docs/project-spec.md](project-spec.md) for global project conventions,
language rules, and quality gates that apply to this feature.
```

### 5. Integration with orchestrate

For feature development, the orchestrate flow becomes:
1. **feature-spec** → `docs/features/<feature>-spec.md` (this step)
2. **design** → `docs/features/<feature>-design.md` (reads feature spec + project spec)
3. **plan** → `docs/features/<feature>-plan.md`
4. **implement** → `docs/features/<feature>-implementation.md`
5. **verify** → `docs/features/<feature>-verification.md`
6. **commit** → append to `docs/commits.md`
7. **pr** → `docs/features/<feature>-pr.md` or append to main PR

Note: `setup-project` is NOT used for feature development (only for project setup).

### 6. Feature directory structure

Feature specifications and their related documents should be organized under:
```
docs/features/
├── <feature-1>/
│   ├── spec.md
│   ├── design.md
│   ├── plan.md
│   ├── implementation.md
│   └── verification.md
├── <feature-2>/
│   ├── spec.md
│   └── ...
└── README.md (optional index)
```

Or alternatively, flat structure:
```
docs/features/
├── <feature-1>-spec.md
├── <feature-1>-design.md
├── <feature-2>-spec.md
└── <feature-2>-design.md
```

Use the flat structure by default for simplicity.

## Relationship with project-spec

- **project-spec**: Global, one per project, contains language, database, framework, conventions
- **feature-spec**: Feature-specific, many per project, contains feature requirements and context

The feature-spec skill assumes that `project-spec` has already been created and
the project has been set up using `setup-project`. All feature specifications
reference the project spec for global context.
