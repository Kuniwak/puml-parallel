Drivers
=======

A driver is a capability over a model (docs/MODEL.md), such as bounded
model checking or replaying traces, together with a communication
interface chosen for the context it runs in: a main over the standard
streams, a Unix domain socket, HTTP, or WebAssembly.


Dependencies
------------

A driver depends only on the model's specification and on the separate
outputs of `emit` it reads (docs/GLUE_PROTOCOL.md, Emitted models). A
driver never depends on another driver.

A driver owns its entry point and its build step: `emit` writes the
model and the outputs, never a main or a driver.


Records
-------

Each driver has a record under docs/drivers/, of these sections:

- **Outputs it reads**: the outputs of `emit` it reads beyond the model,
  each defined in the record itself, so that no record depends on
  another;
- **Operations on values**: what it needs of the binding's values, such
  as equality and hashing, writing a value as a literal of the glue's
  language and reading one back;
- **Formats**: what it writes for other programs to read;
- **Errors**: what it refuses and how it fails;
- where the driver has them, **Modes** (the ways it compares or runs),
  **Findings** (what it reports and when) and **Dumps** (what it keeps of
  a walk to take it up again);
- **Rationale**.

The sections come in that order, each a heading of its own.

A record lists no arguments or options: those are the driver's `-h`.


Rationale
---------

Maintainability: a driver reads only what its record names, so a driver
is added or changed without touching the model or another driver, and
the model does not grow with each driver. Functionality: the same
capability can serve a terminal, a page or a server by its interface
alone.
