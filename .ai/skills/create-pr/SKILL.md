---
name: create-pr
---

Create a Pull Request in draft state. Use one of the following templates depending on the nature of the PR. If the commits have not been pushed yet, push them first.

Before marking the PR ready for review, run the design-review agent (.ai/agents/design-review.md) on the PR's whole diff, fix every NG, and repeat until it reports none. Then end the PR body's last section with the line `design-review: PASS (<commit>)`, naming the head commit reviewed. After every later push, rerun the review and update the line, unless every change after the commit reviewed only brings the base branch in (a merge of the base branch, a rebase onto it, and the resolution of their conflicts): then keep the line as it is.

# Feature addition

Treat the change as a feature addition when new normal-case behavior is defined for an input that would previously have been an error case or implementation-dependent behavior.

```markdown
# Requirement

...

# Specification

...

# Notes, including inferred assumptions

...
```

# Fix

Treat the change as a fix when the implementation previously produced an output different from the specification for an input defined by the specification, meaning the implementation was defective, and the work makes it conform to the specified behavior.

```markdown
# Problem, such as errors

...

# Cause and evidence

...

# Fix options considered

...

# Selected fix and rationale

...

# Notes, including inferred reasoning

...
```
