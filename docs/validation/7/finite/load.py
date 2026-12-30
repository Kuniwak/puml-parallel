import os
import sys

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
for d in ("common", "1", "3", "4", "5", "6"):
    sys.path.insert(0, os.path.join(here, "..", "..", d, "finite"))
