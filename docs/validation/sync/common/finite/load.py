import os
import sys

here = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, here)
sys.path.insert(0, os.path.join(here, "..", "..", "..", "common", "finite"))
sys.path.insert(0, os.path.join(here, "..", "..", "..", "1", "finite"))
