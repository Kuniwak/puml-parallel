"""The definitions of examples/csdfirbmc/printer_retry_formal.puml: the constants its
Python atoms name, and the functions its checks data
(printer_retry_formal_checks.json) names, given to the reference glue as
DEFS.

The fairness assumption of the diagram becomes the bound RETRIES on the retry
count: a run cannot jam forever. The refills are bounded by the diagram's own
補充回数, so every total stays finite without a domain for it.
"""
LIMIT = 3          # 印刷上限
BASE_WASTE = 1     # 印刷 waste before any retry; the check at 印刷 time uses it.
                   # Try waste(RETRIES) in its place in printer_retry_formal.puml.
RETRIES = 2        # the assume note, as a bound
REFILLS = 2        # how many refills the scenario allows
INITIAL = 4


def waste(再試行回数):
    """Each retry jams one more sheet."""
    return BASE_WASTE + 再試行回数


# The updates of the running totals the diagram does not keep.
def 補充を足す(総補充, 補充数):
    return 総補充 + 補充数


def 印刷を足す(総印刷, 印刷枚数):
    return 総印刷 + 印刷枚数


def 損紙を足す(総損紙, 再試行回数):
    return 総損紙 + waste(再試行回数)


def 回収を足す(回収済み損紙, 未回収損紙):
    return 回収済み損紙 + 未回収損紙


# The invariants.
def 用紙の収支(用紙, 総補充, 総印刷, 総損紙, 回収済み損紙):
    """A job takes its sheets plus the jammed ones, a refill adds its sheets as is."""
    return 用紙 == INITIAL + 総補充 - 総印刷 - 総損紙 + 回収済み損紙


def 回収後の収支(用紙, 未回収損紙, 総補充, 総印刷):
    """Once every jam is cleared and re-fed, the tray is refills minus printed sheets."""
    return 未回収損紙 != 0 or 用紙 == INITIAL + 総補充 - 総印刷


def 上限内(印刷枚数):
    """The job in progress is within the limit."""
    return 印刷枚数 <= LIMIT


# The types the checks data names, and the initial values of its ghosts.
def JobSize():
    return (1, 2, 3)


def RefillSize():
    return (1, 2)


def Zero():
    return 0
