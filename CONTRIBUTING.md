# Contributing

## Triaging requests

Maintainers weigh a feature request or a proposal by these principles, in this order:

1. **Level up, never match down**: the tools and their notations work alike, at
   the level of the best one. When parts disagree, the best one sets the
   convention, and the others are brought up to it. "The existing code does it
   this way" is never a reason by itself: first ask whether the existing way is
   the best one the project has.
   - The existing way is the best: follow it.
   - A better way exists, or the existing way breaks a design rule
     (.ai/agents/design-review.md): use the better way, even if the change then
     differs from the code around it, and name the parts still to be brought up.
   - A defect found in one part is a defect in every part that shares it, not a
     precedent for new code.
2. **Maintainability**: a change keeps the code small and its parts independent.
3. **Functionality**: what the change lets a user do.

If a problem can be solved by combining existing features, of these tools or of other tools, it is solved that way rather than by a new feature (the Unix philosophy). A request declined on this ground is answered with the combination that solves it.
