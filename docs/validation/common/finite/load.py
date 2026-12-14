import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
for n in "12345":
    sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", n, "finite"))
