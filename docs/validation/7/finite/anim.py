"""The sessions of the animation driver, by the operations of animcmd (DRIVER_ja.md, animcmd). A view is the JSON line an
operation writes."""
from model import TICK, internal, out_edges
from typed import event_json, event_of, state_json


class AnimError(Exception):
    pass


class Animation:
    def __init__(self, t, defs):
        self.t, self.defs, self.sessions, self.made = t, defs, {}, 0

    def _choices(self, path, event=None):
        """[(event or None, edge name or None, post-state or None)] after the path of those chosen."""
        m = self.t.model
        if not path:
            return [(None, None, s) for s in m.init()] if event is None else []
        s = path[-1][2]
        out = []
        for e in out_edges(m, s) if s is not None else []:
            bs = m.events(e, s) if event is None else [b for b in [event_of(self.t, self.defs, event)] if m.is_event(e, s, b)]
            for b in bs:
                if m.guard(e, s, b):
                    out += [(b, m.name(e), s2) for s2 in ([None] if b == TICK else m.trans(e, s, b))]
        return out

    def _event(self, b):
        return None if b is None or internal(b) else event_json(self.t, self.defs, b)

    def _state(self, s):
        return None if s is None else state_json(self.t, self.defs, s)

    def _path(self, session):
        if session is None and len(self.sessions) == 1:
            session = next(iter(self.sessions))
        if session not in self.sessions:
            raise AnimError("no such session, or none named among several")
        return session, self.sessions[session]

    def new(self):
        self.made += 1
        self.sessions[str(self.made)] = []
        return self.show(str(self.made))

    def list(self):
        return list(self.sessions)

    def show(self, session=None, event=None):
        session, path = self._path(session)
        return {"version": 1, "session": session, "state": self._state(path[-1][2]) if path else None,
                "events": [j for j in (self._event(b) for b, _, _ in path) if j is not None],
                "choices": [{"event": self._event(b), "edge": e, "state": self._state(s)}
                            for b, e, s in self._choices(path, event)]}

    def choose(self, number, session=None, event=None):
        session, path = self._path(session)
        choices = self._choices(path, event)
        if not 0 <= number < len(choices):
            raise AnimError("no choice of the number")
        self.sessions[session] = path + [choices[number]]
        return self.show(session)

    def back(self, session=None):
        session, path = self._path(session)
        if not path:
            raise AnimError("no choice to undo")
        self.sessions[session] = path[:-1]
        return self.show(session)

    def close(self, session=None):
        del self.sessions[self._path(session)[0]]
