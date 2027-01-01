# Repository health

Snapshot of 646de5b34c30fa90ce729fb6bf5c67b8a8cc4ad3 committed at 2026-12-30T10:34:22Z, taken at 2027-01-01T05:19:13Z (repohealth v1.202612.2, Biome 2.4.10).

## Areas

| Area | Go lines | Go test lines | Go functions | Go cyclo max | Go cognit sum | Go cognit max | Go over limit | TS lines | TS test lines | TS functions (cognit ≥ 2) | TS cognit sum | TS cognit max | TS over limit | Coverage |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| app | 213 | 127 | 4 | 9 | 15 | 8 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 77.8% |
| audio-generator | 962 | 1447 | 33 | 8 | 86 | 9 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 68.7% |
| auth | 11016 | 20543 | 640 | 12 | 821 | 17 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 86.9% |
| empty | 178 | 0 | 8 | 5 | 13 | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | - |
| init | 2510 | 4885 | 93 | 10 | 299 | 15 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 88.2% |
| lib | 2358 | 5519 | 107 | 10 | 192 | 15 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 78.4% |
| question | 10858 | 20745 | 503 | 11 | 931 | 13 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 86.8% |
| test | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 461 | 1804 | 2 | 4 | 2 | 0 | - |
| web | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 9055 | 18026 | 210 | 797 | 15 | 0 | - |

## Trends

### Coverage by area

| Committed | Rev | app | audio-generator | auth | empty | init | lib | question | test | web |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-11-24T00:05:03+09:00 | 37eda81def47e75d03a5c45789bd5b750fe17153 | 77.8% | 72.3% | 83.9% | - | 86.4% | 74.7% | 85.5% | - | - |
| 2026-11-28T20:16:38+09:00 | 7c740a295ca16f653fd0f5ca42cc06c8fc52d517 | 77.8% | 72.7% | 83.9% | - | 87.4% | 74.4% | 85.4% | - | - |
| 2026-12-30T10:34:22Z | 646de5b34c30fa90ce729fb6bf5c67b8a8cc4ad3 | 77.8% | 68.7% | 86.9% | - | 88.2% | 78.4% | 86.8% | - | - |

### Go cognitive complexity (sum)

| Committed | Rev | app | audio-generator | auth | empty | init | lib | question | test | web |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-11-24T00:05:03+09:00 | 37eda81def47e75d03a5c45789bd5b750fe17153 | 15 | 85 | 786 | 13 | 266 | 155 | 961 | 0 | 0 |
| 2026-11-28T20:16:38+09:00 | 7c740a295ca16f653fd0f5ca42cc06c8fc52d517 | 15 | 85 | 786 | 13 | 271 | 161 | 961 | 0 | 0 |
| 2026-12-30T10:34:22Z | 646de5b34c30fa90ce729fb6bf5c67b8a8cc4ad3 | 15 | 86 | 821 | 13 | 299 | 192 | 931 | 0 | 0 |

### TS cognitive complexity (sum)

| Committed | Rev | app | audio-generator | auth | empty | init | lib | question | test | web |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 2026-11-24T00:05:03+09:00 | 37eda81def47e75d03a5c45789bd5b750fe17153 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 4 | 785 |
| 2026-11-28T20:16:38+09:00 | 7c740a295ca16f653fd0f5ca42cc06c8fc52d517 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 4 | 785 |
| 2026-12-30T10:34:22Z | 646de5b34c30fa90ce729fb6bf5c67b8a8cc4ad3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 4 | 797 |

## Cross-area changes

### Months

| Month | PRs | Cross-area | Cross-area (backend) |
| --- | --- | --- | --- |
| 2026-03 | 15 | 8 | 0 |
| 2026-04 | 60 | 34 | 17 |
| 2026-05 | 20 | 10 | 3 |
| 2026-06 | 22 | 4 | 2 |
| 2026-07 | 11 | 0 | 0 |
| 2026-10 | 65 | 7 | 3 |
| 2026-11 | 97 | 21 | 4 |
| 2026-12 | 32 | 6 | 5 |

### Pairs

| Areas | PRs |
| --- | --- |
| auth + question | 30 |
| auth + init | 25 |
| question + web | 22 |
| auth + lib | 20 |
| lib + question | 19 |
| init + question | 18 |
| auth + web | 14 |
| init + lib | 13 |
| app + auth | 12 |
| app + question | 12 |

## Dependencies

### Area imports

| From | To | Imports |
| --- | --- | --- |
| auth | lib | 37 |
| question | lib | 26 |
| app | lib | 7 |
| empty | lib | 5 |
| init | auth | 5 |
| init | lib | 5 |
| app | question | 4 |
| app | auth | 2 |

### Stability

| Package | Afferent | Efferent | Instability |
| --- | --- | --- | --- |
| `cocotola-audio-generator/domain` | 2 | 0 | 0.000 |
| `cocotola-auth/domain` | 31 | 3 | 0.088 |
| `cocotola-auth/domain/group` | 2 | 2 | 0.500 |
| `cocotola-auth/domain/rbac` | 10 | 1 | 0.091 |
| `cocotola-auth/domain/space` | 4 | 1 | 0.200 |
| `cocotola-auth/domain/token` | 2 | 1 | 0.333 |
| `cocotola-auth/domain/user` | 5 | 1 | 0.167 |
| `cocotola-lib/domain` | 8 | 0 | 0.000 |
| `cocotola-lib/domain/audio` | 1 | 0 | 0.000 |
| `cocotola-lib/domain/idset` | 3 | 0 | 0.000 |
| `cocotola-lib/domain/versioned` | 8 | 0 | 0.000 |
| `cocotola-question/domain` | 20 | 2 | 0.091 |
| `cocotola-question/domain/question` | 6 | 2 | 0.250 |
| `cocotola-question/domain/reference` | 2 | 1 | 0.333 |
| `cocotola-question/domain/study` | 2 | 1 | 0.333 |
| `cocotola-question/domain/workbook` | 7 | 2 | 0.222 |

## Hotspots

| File | Score | Churn | Recent churn | Cognit sum | Cognit max |
| --- | --- | --- | --- | --- | --- |
| `cocotola-init/initialize/initializer.go` | 1040 | 26 | 10 | 40 | 8 |
| `cocotola-init/seed/workbook_seeder.go` | 1040 | 16 | 12 | 65 | 13 |
| `cocotola-web/app/routes/workbooks.$workbookId.tsx` | 931 | 19 | 10 | 49 | 14 |
| `cocotola-question/domain/question/question.go` | 720 | 15 | 9 | 48 | 13 |
| `cocotola-web/app/routes/workbooks.$workbookId.study.tsx` | 660 | 22 | 11 | 30 | 9 |
| `cocotola-web/app/routes/workbooks.index.tsx` | 646 | 19 | 7 | 34 | 11 |
| `cocotola-question/domain/question/content.go` | 530 | 10 | 5 | 53 | 12 |
| `cocotola-question/gateway/question_repository.go` | 510 | 10 | 4 | 51 | 12 |
| `cocotola-question/usecase/workbook/create_workbook_command.go` | 504 | 18 | 5 | 28 | 10 |
| `cocotola-question/gateway/auth_client.go` | 432 | 18 | 8 | 24 | 5 |

## Functions

| Lang | Function | File | Line | Cognit | Cyclo |
| --- | --- | --- | --- | --- | --- |
| go | `(*ListSpacesQuery).ListSpaces` | `cocotola-auth/usecase/space/list_spaces_query.go` | 40 | 17 | 12 |
| go | `validateSeeds` | `cocotola-init/seed/loader.go` | 58 | 15 | 8 |
| go | `(CSVWorkbookManifest).validate` | `cocotola-init/seed/manifest.go` | 65 | 15 | 9 |
| go | `Run` | `cocotola-lib/process/multiprocess.go` | 22 | 15 | 8 |
| go | `(*WorkbookSeeder).SeedWorkbooks` | `cocotola-init/seed/workbook_seeder.go` | 155 | 13 | 8 |
| go | `(*Question).validateContent` | `cocotola-question/domain/question/question.go` | 129 | 13 | 10 |
| go | `indexWorkbooksBySeedKey` | `cocotola-init/seed/workbook_seeder.go` | 353 | 12 | 9 |
| go | `validateChoices` | `cocotola-question/domain/question/content.go` | 198 | 12 | 9 |
| go | `(*QuestionRepository).Create` | `cocotola-question/gateway/question_repository.go` | 181 | 12 | 9 |
| go | `(*CheckHandler).Check` | `cocotola-auth/controller/handler/authz/check_handler.go` | 48 | 11 | 12 |
| ts | `(anonymous)` | `cocotola-web/app/hooks/use-study-resume.ts` | 50 | 15 | - |
| ts | `loader` | `cocotola-web/app/routes/auth.callback.tsx` | 15 | 14 | - |
| ts | `WorkbookDetail` | `cocotola-web/app/routes/workbooks.$workbookId.tsx` | 250 | 14 | - |
| ts | `keyAction` | `cocotola-web/app/components/study/question-types/ordering/keyboard.ts` | 101 | 12 | - |
| ts | `AddQuestionSection` | `cocotola-web/app/components/workbook/add-question-section.tsx` | 253 | 11 | - |
| ts | `(anonymous)` | `cocotola-web/app/lib/observability/tracing.server.ts` | 23 | 11 | - |
| ts | `parseState` | `cocotola-web/app/lib/study-session.ts` | 105 | 11 | - |
| ts | `handleCreateIntent` | `cocotola-web/app/routes/workbooks.index.tsx` | 64 | 11 | - |
| ts | `(anonymous)` | `cocotola-web/app/components/study/question-types/ordering/answer-line.tsx` | 73 | 10 | - |
| ts | `StartStudyDialog` | `cocotola-web/app/components/study/start-study-dialog.tsx` | 31 | 10 | - |

## Coverage

### Layers

| Area | Layer | Covered | Lines | Coverage |
| --- | --- | --- | --- | --- |
| app | `config` | 21 | 27 | 77.8% |
| audio-generator | `.` | 14 | 75 | 18.7% |
| audio-generator | `config` | 8 | 22 | 36.4% |
| audio-generator | `gateway` | 171 | 252 | 67.9% |
| audio-generator | `usecase` | 153 | 155 | 98.7% |
| auth | `.` | 16 | 54 | 29.6% |
| auth | `config` | 21 | 27 | 77.8% |
| auth | `controller` | 887 | 1113 | 79.7% |
| auth | `domain` | 1112 | 1166 | 95.4% |
| auth | `gateway` | 1153 | 1451 | 79.5% |
| auth | `initialize` | 138 | 144 | 95.8% |
| auth | `service` | 369 | 371 | 99.5% |
| auth | `usecase` | 998 | 1076 | 92.8% |
| init | `config` | 50 | 56 | 89.3% |
| init | `gateway` | 138 | 181 | 76.2% |
| init | `importer` | 82 | 82 | 100.0% |
| init | `initialize` | 252 | 290 | 86.9% |
| init | `seed` | 539 | 594 | 90.7% |
| lib | `controller` | 322 | 338 | 95.3% |
| lib | `domain` | 46 | 46 | 100.0% |
| lib | `gateway` | 472 | 699 | 67.5% |
| lib | `i18n` | 3 | 3 | 100.0% |
| lib | `process` | 29 | 29 | 100.0% |
| lib | `telemetry` | 13 | 16 | 81.2% |
| lib | `usecase` | 8 | 8 | 100.0% |
| question | `config` | 19 | 25 | 76.0% |
| question | `contentjson` | 43 | 43 | 100.0% |
| question | `controller` | 1189 | 1577 | 75.4% |
| question | `domain` | 991 | 1006 | 98.5% |
| question | `gateway` | 929 | 1084 | 85.7% |
| question | `initialize` | 88 | 88 | 100.0% |
| question | `service` | 354 | 378 | 93.7% |
| question | `usecase` | 1135 | 1272 | 89.2% |

### Reports

| File | Modified | Skipped |
| --- | --- | --- |
| `coverage.lcov` | 2027-01-01T05:19:03Z | 0 |

## Largest files

| File | Area | Lang | Lines |
| --- | --- | --- | --- |
| `cocotola-auth/service/auth/auth.go` | auth | go | 420 |
| `cocotola-question/service/study/study.go` | question | go | 419 |
| `cocotola-init/seed/workbook_seeder.go` | init | go | 414 |
| `cocotola-web/app/routes/workbooks.$workbookId.tsx` | web | ts | 401 |
| `cocotola-web/app/routes/workbooks.$workbookId.study.tsx` | web | ts | 388 |
| `cocotola-web/app/routes/settings.tsx` | web | ts | 378 |
| `cocotola-web/app/routes/workbooks.index.tsx` | web | ts | 378 |
| `cocotola-init/initialize/initializer.go` | init | go | 377 |
| `cocotola-question/domain/question/question.go` | question | go | 368 |
| `cocotola-question/gateway/question_repository.go` | question | go | 368 |
