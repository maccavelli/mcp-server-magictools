"""Tests for pty_session.py, the terminal driver (0045-MADR H2), against fake child programs.

One test per pin: pty-winsize, pty-ansi, pty-cursor, pty-early-keys, pty-filter-select, pty-drain, pty-eof,
pty-kill-escalates and pty-timeout. Each fake child is a Python script the test writes into a temporary
directory and runs with this interpreter; no binary of this module runs here. POSIX only: the standard
library has no Windows pseudo-console (0045-MADR W1).
"""

from __future__ import annotations

import errno
import os
import sys
import textwrap
import threading
import time
import unittest
from pathlib import Path
from tempfile import TemporaryDirectory

SCRIPTS = Path(__file__).resolve().parents[2]
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

POSIX = os.name == "posix"
if POSIX:
    from magictools_smoke import pty_session  # noqa: E402

# Shared by the fake children: enter raw mode the way atomicgo's keyboard does, and read one key.
CHILD_PRELUDE = textwrap.dedent(
    """
    import os, sys, termios, time, tty

    def raw():
        fd = sys.stdin.fileno()
        # Input typed before raw mode is lost, as keys sent ahead of a prompt are (0045-MADR H2 (d)).
        termios.tcflush(fd, termios.TCIFLUSH)
        old = termios.tcgetattr(fd)
        tty.setraw(fd)
        return old

    def restore(old):
        termios.tcsetattr(sys.stdin.fileno(), termios.TCSADRAIN, old)

    def key():
        return os.read(sys.stdin.fileno(), 64).decode("utf-8", "replace")

    def out(text):
        sys.stdout.write(text)
        sys.stdout.flush()
    """
)


def child(directory: str, body: str) -> list[str]:
    path = Path(directory) / "child.py"
    path.write_text(CHILD_PRELUDE + textwrap.dedent(body), encoding="utf-8")
    return [sys.executable, "-I", str(path)]


def environment() -> dict[str, str]:
    return {"PATH": os.environ.get("PATH", "/usr/bin:/bin"), "TERM": "xterm-256color", "LANG": "C.UTF-8"}


@unittest.skipUnless(POSIX, "the terminal driver is POSIX only (0045-MADR W1)")
class PtySessionTests(unittest.TestCase):
    def session(self, argv: list[str], **kwargs: object) -> "pty_session.PtySession":
        s = pty_session.PtySession(argv, env=environment(), timeout=10.0, **kwargs)
        s.start()
        self.addCleanup(s.stop)
        return s

    def test_pty_winsize(self) -> None:
        """pty-winsize: the child sees 120 columns by 40 rows before it renders."""
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                size = os.get_terminal_size(sys.stdout.fileno())
                out(f"size={size.columns}x{size.lines}\\n")
            """))
            s.expect("size=120x40")
            self.assertEqual(s.wait(), 0)

    def test_pty_ansi(self) -> None:
        """pty-ansi: CSI and OSC sequences are stripped before matching."""
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                out("\\x1b]0;window title\\x07\\x1b[1;36mChoose\\x1b[0m \\x1b[2Kan \\x1b[38;5;10moption\\x1b[0m:\\n")
            """))
            s.expect("Choose an option:")
            self.assertNotIn("\x1b", s.cleaned())
            self.assertEqual(s.wait(), 0)

    def test_pty_cursor(self) -> None:
        """pty-cursor: a match moves the cursor, so an earlier prompt never matches again."""
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                out("step one\\nQ:\\n")
                time.sleep(0.5)
                out("step two\\nQ:\\n")
            """))
            s.expect("step one")
            s.expect("Q:")
            s.expect("Q:")
            self.assertIn("step two", s.cleaned()[: s.cursor])
            self.assertEqual(s.wait(), 0)

    def test_pty_early_keys(self) -> None:
        """pty-early-keys: keys wait for the prompt and for raw mode; sent ahead, the child drops them."""
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                out("Proceed? [y/N] ")
                time.sleep(0.6)
                old = raw()
                answer = key()
                restore(old)
                out(f"\\nanswer={answer!r}\\n")
            """))
            s.confirm("Proceed?", True)
            s.expect("answer='y'")
            self.assertEqual(s.wait(), 0)

    def test_pty_filter_select(self) -> None:
        """pty-filter-select: the item is chosen by filter text and its highlighted label checked before Enter."""
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                options = ["1. Gemini", "2. Claude (Anthropic)", "3. Ollama (local)", "4. Together AI"]
                def render(flt):
                    shown = [o for o in options if flt.lower() in o.lower()] or []
                    out("Choose a provider: [type to search]: " + flt + "\\n")
                    for i, o in enumerate(shown):
                        out(("> " if i == 0 else "  ") + o + "\\n")
                    return shown
                flt = ""
                shown = render(flt)
                old = raw()
                while True:
                    k = key()
                    if k == "\\r":
                        break
                    flt += k
                    shown = render(flt)
                restore(old)
                out("selected: " + (shown[0] if shown else "<none>") + "\\n")
            """))
            s.select("Choose a provider", "Ollama", "3. Ollama (local)")
            s.expect("selected: 3. Ollama (local)")
            self.assertEqual(s.wait(), 0)

    def test_pty_drain(self) -> None:
        """pty-drain: the child writes 1 MiB before prompting and never blocks on a full buffer."""
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                block = ("x" * 1023 + "\\n")
                for _ in range(1024):
                    sys.stdout.write(block)
                sys.stdout.flush()
                out("Ready? [Y/n] ")
                old = raw()
                k = key()
                restore(old)
                out("\\ndone\\n")
            """))
            s.confirm("Ready?", True)
            s.expect("done")
            self.assertGreaterEqual(len(s.transcript()), 1024 * 1024)
            self.assertEqual(s.wait(), 0)

    def test_pty_eof(self) -> None:
        """pty-eof: end of output is EIO (Linux) or an empty read (macOS); both end the reader."""
        for name, ending in (("eio", OSError(errno.EIO, "Input/output error")), ("empty", b"")):
            with self.subTest(ending=name):
                chunks: list[object] = [b"hello\n", ending]

                def read(fd: int, size: int) -> bytes:
                    if not chunks:
                        raise AssertionError("read after the end of output")
                    item = chunks.pop(0)
                    if isinstance(item, BaseException):
                        raise item
                    return item  # type: ignore[return-value]

                sink: list[bytes] = []
                done = threading.Event()
                worker = threading.Thread(
                    target=lambda: (pty_session.read_until_end(7, read, sink.append), done.set()), daemon=True
                )
                worker.start()
                self.assertTrue(done.wait(3.0), f"the reader did not end on {name}")
                self.assertEqual(b"".join(sink), b"hello\n")
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                out("bye\\n")
            """))
            s.expect("bye")
            self.assertEqual(s.wait(), 0)

    def test_pty_kill_escalates(self) -> None:
        """pty-kill-escalates: a child that ignores SIGTERM is killed after the grace period."""
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                import signal
                signal.signal(signal.SIGTERM, signal.SIG_IGN)
                out("stubborn\\n")
                time.sleep(60)
            """), grace=0.5)
            s.expect("stubborn")
            started = time.monotonic()
            s.stop()
            self.assertLess(time.monotonic() - started, 5.0)
            self.assertIsNotNone(s.returncode(), "the child is still running after stop")

    def test_pty_timeout(self) -> None:
        """pty-timeout: every wait is bounded; a timeout names the awaited text and the transcript's tail."""
        with TemporaryDirectory() as directory:
            s = self.session(child(directory, """
                out("something else\\n")
                time.sleep(30)
            """))
            errors: list[BaseException] = []

            def wait() -> None:
                try:
                    s.expect("never printed", timeout=0.5)
                except BaseException as exc:  # noqa: BLE001 - the test inspects what was raised
                    errors.append(exc)

            worker = threading.Thread(target=wait, daemon=True)
            worker.start()
            worker.join(5.0)
            self.assertFalse(worker.is_alive(), "expect() did not return within its bound")
            self.assertEqual(len(errors), 1)
            self.assertIsInstance(errors[0], pty_session.PtyTimeout)
            self.assertIn("never printed", str(errors[0]))
            self.assertIn("something else", str(errors[0]))


if __name__ == "__main__":
    unittest.main()
