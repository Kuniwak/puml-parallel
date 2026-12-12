Model server
============

Serves the model protocol, the requests `hello`, `initial`,
`transitions`, `inputs`, `values` and `cancel`, over HTTP, one request to one answer, so that a page or a tool
reaches a model hosted where the user chooses. `csdfbridge-http` is this
driver: it serves the protocol of a model it runs, or relays each request
to a server elsewhere.


Outputs it reads
----------------

| Output | Definition |
|---|---|
| `sample` | `sample(T) ⊆ values(T)`, finite, per type `T`: the candidates it suggests |
| `edges` | per edge index, the control state it leaves, its event pattern, and the file and line it was drawn at |
| `json` | per type, writing a value as JSON and reading it back |


Operations on values
--------------------

Writing a value as JSON and reading one back, per type.


Formats
-------

One HTTP request per message of the model protocol, its body the
request, its answer the protocol's answer: `initial`, `transitions` (with
optional `inputs` and `choices`), `inputs`, `values`, `hello` and
`cancel`, each as the model defines it.


Errors
------

A request the model fails on is answered with the protocol's error
answer. Authentication and CORS are options of the server; no tool and
no glue knows of them.


Rationale
---------

A page stays files a static host serves, and the backend runs where the
user chooses.
