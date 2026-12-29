# Instructions for agents

The design and implementation plan is in `docs/PLAN.md`.

## Test scenarios

`docs/test-scenarios/` says what an external tester checks on a test server after each release.

- A change to behaviour updates the affected scenarios in the same pull request.
- A new feature gets new scenarios.
- The owner of the site decides what is tested. Mark every new scenario as **(proposed)** and ask about it.
- Write what to test and what to expect on Erastack, in English, not how the testing tool works.

## Proposed items need approval

Anything marked **(proposed)** in the docs has not been approved by the project owner.

- Ask the owner to approve a proposed item before implementing it or treating it as decided.
- Mark every new idea or change that the owner did not ask for as **(proposed)**, and ask about it.
- Remove the mark only after the owner approves the item. If it is rejected, remove or rewrite the item.
- Silence or approval of something else is not approval.
