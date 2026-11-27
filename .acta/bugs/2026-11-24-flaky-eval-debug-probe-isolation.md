---
id: BUG-0107
hash: eyi1xij
priority: medium
flaky_tests: ['eval:debug-probe-isolation']
---
# Flaky test eval:debug-probe-isolation

## Symptom

eval:debug-probe-isolation fails now and then and passes when run again.

BUG-0097 was fixed in 9433ba2600ac91bdd5f916829bf28993d8cb27fb, and the test flaked again.

## Root cause

Not known yet.

## Flakes

- 2026-11-24 19:32:38 PLN-0254
- 2026-11-27 22:36:33 PLN-0255
