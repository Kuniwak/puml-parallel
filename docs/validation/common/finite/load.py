import os
import sys

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
for n in "12345":
    sys.path.insert(0, os.path.join(here, "..", "..", n, "finite"))
