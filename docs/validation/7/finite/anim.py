"""The sessions of the animation driver (DRIVER_ja.md, アニメーションドライバー): handle answers one request by one reply,
both as ANIMATION_JSON_ja.md's JSON. A session keeps a run of the model with the edge of each event."""
from dataclasses import dataclass

from model import TICK, internal, out_edges
from typed import event_json, event_of, state_json

FIELDS = {"NEW": set(), "LIST": set(), "SHOW": {"session"}, "SHOW_EVENT": {"session", "event"},
          "CHOOSE_INITIAL_STATE": {"session", "choice"}, "CHOOSE_EVENT": {"session", "choice"}, "ENTER_EVENT": {"session", "event", "choice"},
          "CHOOSE_POST_STATE": {"session", "choice"}, "BACK": {"session"},
          "CLOSE": {"session"}}  # of each method, beside version and method


@dataclass(frozen=True)
class Session:
    """run: an initial state, then in turn a pair of an edge and an event, and a state. chosen: the pair whose
    post-state is not chosen yet, None in every other phase."""
    phase: str
    run: tuple = ()
    chosen: tuple | None = None


INITIAL, EVENT, POST, ENDED = "SELECTING_INITIAL_STATE", "SELECTING_EVENT", "SELECTING_POST_STATE", "ENDED"


class AnimError(Exception):
    pass


class Animation:
    def __init__(self, t, defs):
        self.t, self.defs, self.sessions, self.made = t, defs, {}, 0

    def handle(self, request):
        op = request.get("method")
        try:
            if request.get("version") != 1 or op not in FIELDS or not set(request) - {"version", "method"} <= FIELDS[op]:
                raise AnimError("an unknown version, operation or field")
            return {"version": 1, **getattr(self, op.lower())(**{k: v for k, v in request.items() if k in FIELDS[op]})}
        except AnimError as e:
            return {"version": 1, "error": str(e)}

    def _choices(self, v):
        """What may be chosen in v: states, or pairs of an edge and an event."""
        m = self.t.model
        if v.phase == INITIAL:
            return m.init()
        if v.phase == EVENT:
            return self._events(v, m.events)
        if v.phase == POST:
            e, b = v.chosen
            return m.trans(e, v.run[-1], b)
        return []

    def _events(self, v, events):
        """The pairs of an edge from the last state of v and one of its events whose guard is true."""
        m, s = self.t.model, v.run[-1]
        return [(e, b) for e in out_edges(m, s) for b in events(e, s) if m.guard(e, s, b)]

    def _given(self, v, event):
        """The pairs of an edge and the event of the JSON, whether the event enumerator lists it or not."""
        if event is None:
            raise AnimError("no event")
        b = event_of(self.t, self.defs, event)
        return self._events(v, lambda e, s: [b] if self.t.model.is_event(e, s, b) else [])

    def _event(self, b):
        return None if internal(b) else event_json(self.t, self.defs, b)

    def _pair(self, pair):
        return {"edge": self.t.model.name(pair[0]), "event": self._event(pair[1])}

    def _state(self, s):
        return state_json(self.t, self.defs, s)

    def _session(self, session, phase=None):
        if session is None and len(self.sessions) == 1:
            session = next(iter(self.sessions))
        if session not in self.sessions:
            raise AnimError("no such session, or none named where there is not one alone")
        v = self.sessions[session]
        if phase not in (None, v.phase):
            raise AnimError("a request of another phase")
        return session, v

    def _view(self, session, choices=None):
        v = self.sessions[session]
        choices = self._choices(v) if choices is None else choices
        trace = [b for _, b in v.run[1::2] if not internal(b)] + ([TICK] if v.phase == ENDED else [])
        return {"session": session, "phase": v.phase, "events": [self._event(b) for b in trace],
                **({"state": self._state(v.run[-1])} if v.run else {}),
                **({"chosen": self._pair(v.chosen)} if v.phase == POST else {}),
                "choices": [(self._pair if v.phase == EVENT else self._state)(c) for c in choices]}

    def _become(self, session, v):
        self.sessions[session] = v
        return self._view(session)

    def _pick(self, choices, choice):
        if choice not in range(len(choices)):
            raise AnimError("no choice of the number")
        return choices[choice]

    def new(self):
        self.made += 1
        return self._become(str(self.made), Session(INITIAL))

    def list(self):
        return {"sessions": list(self.sessions)}

    def show(self, session=None):
        return self._view(self._session(session)[0])

    def show_event(self, session=None, event=None):
        session, v = self._session(session, EVENT)
        return self._view(session, self._given(v, event))

    def choose_initial_state(self, choice=None, session=None):
        session, v = self._session(session, INITIAL)
        return self._become(session, Session(EVENT, (self._pick(self._choices(v), choice),)))

    def choose_event(self, choice=None, session=None):
        session, v = self._session(session, EVENT)
        return self._perform(session, v, self._pick(self._choices(v), choice))

    def enter_event(self, choice=None, session=None, event=None):
        session, v = self._session(session, EVENT)
        return self._perform(session, v, self._pick(self._given(v, event), choice))

    def _perform(self, session, v, pair):
        return self._become(session, Session(ENDED, v.run) if pair[1] == TICK else Session(POST, v.run, pair))

    def choose_post_state(self, choice=None, session=None):
        session, v = self._session(session, POST)
        return self._become(session, Session(EVENT, v.run + (v.chosen, self._pick(self._choices(v), choice))))

    def back(self, session=None):
        session, v = self._session(session)
        if v.phase == INITIAL:
            raise AnimError("no choice to undo")
        if v.phase != EVENT:
            return self._become(session, Session(EVENT, v.run))
        return self._become(session, Session(POST, v.run[:-2], v.run[-2]) if len(v.run) > 1 else Session(INITIAL))

    def close(self, session=None):
        session, _ = self._session(session)
        del self.sessions[session]
        return {"closed": session}
