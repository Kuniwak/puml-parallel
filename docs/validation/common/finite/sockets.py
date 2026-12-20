"""The default sockets of the drivers and of the commands that connect to them, and how a command listens at a path (COMMAND_LINE_ja.md)."""
import errno
import os
import socket
import stat


def anim_socket(env, uid):
    """The default socket of the animation driver and animcmd."""
    return _default(env, uid, "anim.sock")


def difftest_socket(env, uid, lang_index):
    """The default socket of the differential test driver of the representation lang_index."""
    return _default(env, uid, "difftest-%d.sock" % lang_index)


def _default(env, uid, name):
    return os.path.join(env.get("XDG_RUNTIME_DIR") or env.get("TMPDIR") or "/tmp", "csdf-%d" % uid, name)


def listen(path):
    """A socket listening at path, OSError when a process listens there or a file that is no socket is there."""
    os.makedirs(os.path.dirname(path), mode=0o700, exist_ok=True)
    if os.path.lexists(path):
        if not stat.S_ISSOCK(os.lstat(path).st_mode):
            raise OSError(errno.EEXIST, "no socket", path)
        with socket.socket(socket.AF_UNIX) as probe:
            if probe.connect_ex(path) == 0:
                raise OSError(errno.EADDRINUSE, "another process listens", path)
        os.unlink(path)
    s = socket.socket(socket.AF_UNIX)
    s.bind(path)
    s.listen()
    return s
