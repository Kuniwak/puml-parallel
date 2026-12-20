"""The default sockets and the rules of a command that listens (COMMAND_LINE_ja.md), on real Unix domain sockets.

Counterexample: a command that replaces whatever is at the path takes the socket of a driver that is listening, whose
client then talks to another model without a notice. A default that several kinds of drivers share does the same."""
import os
import shutil
import socket
import tempfile
import unittest

from sockets import anim_socket, difftest_socket, listen


class SocketsTest(unittest.TestCase):
    def setUp(self):
        self.dir = tempfile.mkdtemp()
        self.path = os.path.join(self.dir, "a", "anim.sock")

    def tearDown(self):
        shutil.rmtree(self.dir)

    def test_the_default_is_under_the_runtime_directory_or_else_the_temporary_one(self):
        self.assertEqual(anim_socket({"XDG_RUNTIME_DIR": "/run/user/7", "TMPDIR": "/t"}, 7), "/run/user/7/csdf-7/anim.sock")
        self.assertEqual(anim_socket({"TMPDIR": "/t"}, 7), "/t/csdf-7/anim.sock")
        self.assertEqual(anim_socket({"XDG_RUNTIME_DIR": ""}, 7), "/tmp/csdf-7/anim.sock")

    def test_the_drivers_of_each_kind_and_each_representation_have_their_own_default(self):
        env = {"TMPDIR": "/t"}
        self.assertEqual(len({anim_socket(env, 7), difftest_socket(env, 7, 0), difftest_socket(env, 7, 1)}), 3)

    def test_the_directory_made_is_the_owners_alone(self):
        with listen(self.path):
            self.assertEqual(os.stat(os.path.dirname(self.path)).st_mode & 0o777, 0o700)

    def test_a_path_another_process_listens_at_is_an_error_and_stays_its(self):
        with listen(self.path) as first:
            with self.assertRaises(OSError):
                listen(self.path)
            with socket.socket(socket.AF_UNIX) as client:
                client.connect(self.path)
                first.accept()[0].close()

    def test_a_socket_no_process_listens_at_is_replaced(self):
        listen(self.path).close()
        self.assertTrue(os.path.exists(self.path))
        with listen(self.path), socket.socket(socket.AF_UNIX) as client:
            client.connect(self.path)

    def test_a_file_that_is_no_socket_is_an_error_and_is_kept(self):
        path = os.path.join(self.dir, "notes.txt")
        with open(path, "w") as f:
            f.write("kept")
        with self.assertRaises(OSError):
            listen(path)
        with open(path) as f:
            self.assertEqual(f.read(), "kept")


if __name__ == "__main__":
    unittest.main()
