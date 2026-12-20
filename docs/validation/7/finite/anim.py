"""The sessions of the animation driver (DRIVER_ja.md, アニメーションドライバー): handle answers one request by one reply,
both as ANIMATION_JSON_ja.md's JSON. A session is the list of what was chosen: an initial state, then in turn a pair of
an edge and an event, and a post-state."""
from model import TICK, internal, out_edges
from typed import event_json, event_of, state_json

FIELDS = {"new": set(), "list": set(), "show": {"session", "event"}, "choose": {"session", "event", "choice"},
          "back": {"session"}, "close": {"session"}}  # of each operation, beside version and op


class AnimError(Exception):
    pass


class Animation:
    def __init__(self, t, defs):
        self.t, self.defs, self.sessions, self.made = t, defs, {}, 0

    def handle(self, request):
        op = request.get("op")
        try:
            if request.get("version") != 1 or op not in FIELDS or not set(request) - {"version", "op"} <= FIELDS[op]:
                raise AnimError("an unknown version, operation or field")
            return {"version": 1, **getattr(self, op)(**{k: v for k, v in request.items() if k in FIELDS[op]})}
        except AnimError as e:
            return {"version": 1, "error": str(e)}

    def _phase(self, path):
        if not path:
            return "selecting_initial_state"
        if len(path) % 2:
            return "selecting_event"
        return "ended" if path[-1][1] == TICK else "selecting_post_state"

    def _choices(self, path, event=None):
        """What may be chosen after path: states, or pairs of an edge and an event."""
        m, phase = self.t.model, self._phase(path)
        if event is not None and phase != "selecting_event":
            raise AnimError("an event where none is chosen")
        if phase == "selecting_initial_state":
            return m.init()
        if phase == "selecting_post_state":
            e, b = path[-1]
            return m.trans(e, path[-2], b)
        if phase == "ended":
            return []
        s = path[-1]
        given = None if event is None else event_of(self.t, self.defs, event)
        return [(e, b) for e in out_edges(m, s)
                for b in (m.events(e, s) if given is None else [given] if m.is_event(e, s, given) else [])
                if m.guard(e, s, b)]

    def _event(self, b):
        return None if internal(b) else event_json(self.t, self.defs, b)

    def _pair(self, pair):
        return {"edge": self.t.model.name(pair[0]), "event": self._event(pair[1])}

    def _state(self, s):
        return state_json(self.t, self.defs, s)

    def _path(self, session):
        if session is None and len(self.sessions) == 1:
            session = next(iter(self.sessions))
        if session not in self.sessions:
            raise AnimError("no such session, or none named where there is not one alone")
        return session, self.sessions[session]

    def new(self):
        self.made += 1
        self.sessions[str(self.made)] = []
        return self.show(str(self.made))

    def list(self):
        return {"sessions": list(self.sessions)}

    def show(self, session=None, event=None):
        session, path = self._path(session)
        phase, choices = self._phase(path), self._choices(path, event)
        pairs = path[1::2] if phase != "selecting_post_state" else path[1:-1:2]
        return {"session": session, "phase": phase,
                "events": [self._event(b) for _, b in pairs if not internal(b)],
                **({"state": self._state(path[(len(path) - 1) // 2 * 2])} if path else {}),
                **({"chosen": self._pair(path[-1])} if phase == "selecting_post_state" else {}),
                "choices": [(self._pair if phase == "selecting_event" else self._state)(c) for c in choices]}

    def choose(self, choice=None, session=None, event=None):
        session, path = self._path(session)
        choices = self._choices(path, event)
        if choice not in range(len(choices)):
            raise AnimError("no choice of the number")
        self.sessions[session] = path + [choices[choice]]
        return self.show(session)

    def back(self, session=None):
        session, path = self._path(session)
        if not path:
            raise AnimError("no choice to undo")
        self.sessions[session] = path[:-1]
        return self.show(session)

    def close(self, session=None):
        session, _ = self._path(session)
        del self.sessions[session]
        return {"closed": session}
