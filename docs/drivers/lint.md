Lint
====

Judges a model without exploring it, and reports what it finds.


Outputs it reads
----------------

None beyond the model.


Operations on values
--------------------

None.


Formats
-------

Its findings, each a rule, a level (`ERROR` or `WARN`) and a message.


Errors
------

It exits 2 when the model fails.


Rationale
---------

A lint reads the model as every other driver does, so it judges what
the drivers will explore.
