# Contributing

## Triaging requests

Maintainers weigh a feature request or a proposal by these principles, in this order:

1. **Consistency**: the tools and their notations work alike; a change does not set one part apart from the rest.
   Consistency is reached by bringing every part up to the best practice the project has, never by copying a weakness. When parts disagree, the better one sets the convention; a defect found in one part is a defect in every part that shares it, not a precedent for new code. A change that would match existing code at the cost of a design rule (.ai/agents/design-review.md) follows the rule, and names the parts still to be brought in line.

2. **Maintainability**: a change keeps the code small and its parts independent.
3. **Functionality**: what the change lets a user do.

If a problem can be solved by combining existing features, of these tools or of other tools, it is solved that way rather than by a new feature (the Unix philosophy). A request declined on this ground is answered with the combination that solves it.
