"""The checks module of the diagrams of the tutorial whose clauses are in
Python (ja/formal/, en/formal/), in either language: the values of their
types. A count of the tutorial does not go past 10; 11 is one more, so a
walk that reaches 10 reports the bound reached, not a deadlock."""
from csdfbmc.values import sample

TYPES = {
    "Nat": sample(range(11), beyond=[11]),
}
