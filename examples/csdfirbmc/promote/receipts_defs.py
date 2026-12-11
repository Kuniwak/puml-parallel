"""The definitions of RECEIPTS.puml here, given to the reference glue as DEFS:
a quantity is received in whole boxes of BOX, and each receipt ID has its
day of receipt in RECEIVED_ON."""

from csdfbmc.values import sample

BOX = 6
RECEIVED_ON = {"i1": "d1", "i2": "d1", "i3": "d2", "i4": "d2"}


# The types the checks data names.
def ReceiptId():
    return sample(("i1", "i2", "i3"), ("i4",))


def Date():
    return ("d1", "d2")


def Quantity():
    return (3, 6, 12)
