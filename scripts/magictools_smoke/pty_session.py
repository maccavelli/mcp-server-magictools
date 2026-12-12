"""A terminal driver for the configure wizard and init --force under a pseudo-terminal (0045-MADR H2).

POSIX only: Python's standard library has no Windows pseudo-console (0045-MADR W1). Standard library only.

The pins of H2, each with a test in tests/test_pty_session.py:

(a) the window is 120 columns by 40 rows, set on the terminal before the child starts (pterm falls back to 80 by
    10 otherwise, which windows a select list);
(b) ANSI CSI and OSC sequences are stripped before matching;
(c) expect consumes from a cursor: a match moves the cursor past it, so an earlier prompt never matches again;
(d) keys are sent only after the awaited prompt has rendered and the child has put the terminal in raw mode
    (pterm's keyboard reads /dev/tty in raw mode; keys typed before that are lost or line-buffered);
(e) a select is answered by filter text, and the highlighted item's label is checked before Enter;
(f) a reader thread drains the terminal continuously, so the child never blocks on a full buffer;
(g) end of output is EIO (Linux) or an empty read (macOS);
(h) stopping the child escalates SIGTERM, a grace period (5 s), then SIGKILL, for the child this driver started.

Every wait is bounded (30 s by default); a timeout names the awaited text and the cleaned transcript's tail.

The key bytes pterm v0.12.83 reads through atomicgo.dev/keyboard v0.2.9 (0045-PLAN, Phase 0 step 4): Enter is a
lone CR; Delete is ESC [ 3 ~, which clears a text input's default before typing starts; Tab confirms a
multiselect; runes typed in one write arrive as one key and are appended to a select's filter or an input's text.
A control key and text in one read are not parsed, so each is written separately, KEY_GAP apart.
"""

from __future__ import annotations

import errno
import os
import re
import shutil
import signal
import subprocess
import sys
import termios
import threading
import time
from collections.abc import Callable
from pathlib import Path

COLUMNS = 120
ROWS = 40
DEFAULT_TIMEOUT = 30.0
DEFAULT_GRACE = 5.0
KEY_GAP = 0.15
ENTER = "\r"
DELETE = "\x1b[3~"
TAB = "\t"
# pterm's select and multiselect render "<title> [type to search]: <filter>" above their items.
FILTER_PLACEHOLDER = "[type to search]"

# CSI (ESC [ ... final), OSC (ESC ] ... BEL or ESC \), and two-character escapes (ESC 7, ESC 8, ESC M, ...).
_ANSI = re.compile(r"\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[@-Z\\-_78=>]")
# An escape sequence cut off at the end of what has been read so far.
_PARTIAL = re.compile(r"\x1b(?:\[[0-?]*[ -/]*|\][^\x07\x1b]*)?$")
_HIGHLIGHT = re.compile(r"^> (.*)$", re.MULTILINE)

# Started by Popen in a new session: makes the pseudo-terminal the child's controlling terminal and its stdio,
# sets the window size, then replaces itself with the target, which keeps this process id.
_TRAMPOLINE = """
import fcntl, os, sys, termios
fd, rows, cols, cwd, target = int(sys.argv[1]), int(sys.argv[2]), int(sys.argv[3]), sys.argv[4], sys.argv[5:]
fcntl.ioctl(fd, termios.TIOCSCTTY, 0)
termios.tcsetwinsize(fd, (rows, cols))
for n in (0, 1, 2):
    os.dup2(fd, n)
if fd > 2:
    os.close(fd)
if cwd:
    os.chdir(cwd)
os.execv(target[0], target)
"""


class PtyError(RuntimeError):
    """The terminal session cannot continue."""


class PtyTimeout(PtyError):
    """An awaited text did not appear within its bound."""


def clean(text: str) -> str:
    """Strip ANSI CSI and OSC sequences and carriage returns (H2 (b))."""

    text = _PARTIAL.sub("", text)
    return _ANSI.sub("", text).replace("\r", "")


def read_until_end(fd: int, read: Callable[[int, int], bytes], sink: Callable[[bytes], None]) -> None:
    """Read fd until end of output: EIO on Linux, an empty read on macOS (H2 (g))."""

    while True:
        try:
            chunk = read(fd, 65536)
        except OSError as exc:
            if exc.errno == errno.EIO:
                return
            raise
        if not chunk:
            return
        sink(chunk)


class PtySession:
    """One child program under a pseudo-terminal, driven by expect and key methods."""

    def __init__(
        self,
        argv: list[str],
        *,
        env: dict[str, str],
        cwd: Path | str | None = None,
        timeout: float = DEFAULT_TIMEOUT,
        grace: float = DEFAULT_GRACE,
        columns: int = COLUMNS,
        rows: int = ROWS,
    ) -> None:
        self.argv = list(argv)
        self.env = dict(env)
        self.cwd = str(cwd) if cwd is not None else ""
        self.timeout = timeout
        self.grace = grace
        self.columns = columns
        self.rows = rows
        self.cursor = 0
        self._raw = bytearray()
        self._lock = threading.Condition()
        self._ended = False
        self._master: int | None = None
        self._process: subprocess.Popen[bytes] | None = None
        self._reader: threading.Thread | None = None

    # --- life cycle -------------------------------------------------------------------------------------

    def start(self) -> None:
        target = self.argv[0]
        if os.sep not in target:
            found = shutil.which(target, path=self.env.get("PATH"))
            if found is None:
                raise PtyError(f"{target} is not on the child's PATH")
            target = found
        master, slave = os.openpty()
        try:
            # The child inherits the terminal's descriptor, so it is open before this process closes its copy;
            # opened by name in the child instead, macOS ends the master's output in between.
            self._process = subprocess.Popen(
                [sys.executable, "-I", "-c", _TRAMPOLINE, str(slave), str(self.rows), str(self.columns), self.cwd,
                 target, *self.argv[1:]],
                env=self.env,
                stdin=subprocess.DEVNULL,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL,
                start_new_session=True,
                pass_fds=(slave,),
            )
        finally:
            os.close(slave)
        self._master = master
        self._reader = threading.Thread(target=self._drain, name="pty-reader", daemon=True)
        self._reader.start()

    def _drain(self) -> None:
        assert self._master is not None
        try:
            read_until_end(self._master, os.read, self._append)
        finally:
            with self._lock:
                self._ended = True
                self._lock.notify_all()

    def _append(self, chunk: bytes) -> None:
        with self._lock:
            self._raw.extend(chunk)
            self._lock.notify_all()

    def wait(self, timeout: float | None = None) -> int:
        """Wait for the child to exit and its output to end; return its exit status."""

        assert self._process is not None
        bound = self.timeout if timeout is None else timeout
        try:
            code = self._process.wait(timeout=bound)
        except subprocess.TimeoutExpired as exc:
            raise PtyTimeout(f"the child did not exit within {bound:g}s; transcript tail: {self.tail()!r}") from exc
        if self._reader is not None:
            self._reader.join(bound)
        return code

    def returncode(self) -> int | None:
        return None if self._process is None else self._process.poll()

    def stop(self) -> None:
        """Stop the child this session started: SIGTERM, the grace period, then SIGKILL (H2 (h))."""

        process = self._process
        if process is not None and process.poll() is None:
            try:
                process.send_signal(signal.SIGTERM)
                process.wait(timeout=self.grace)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait(timeout=self.grace)
            except ProcessLookupError:
                pass
        if self._master is not None:
            if self._reader is not None:
                self._reader.join(1.0)
            try:
                os.close(self._master)
            except OSError:
                pass
            self._master = None

    # --- reading ----------------------------------------------------------------------------------------

    def transcript(self) -> str:
        with self._lock:
            return bytes(self._raw).decode("utf-8", errors="replace")

    def cleaned(self) -> str:
        return clean(self.transcript())

    def tail(self, size: int = 1500) -> str:
        return self.cleaned()[-size:]

    def _await(self, found: Callable[[str], int | None], what: str, timeout: float | None) -> None:
        bound = self.timeout if timeout is None else timeout
        deadline = time.monotonic() + bound
        with self._lock:
            while True:
                text = clean(bytes(self._raw).decode("utf-8", errors="replace"))
                end = found(text)
                if end is not None:
                    self.cursor = end
                    return
                remaining = deadline - time.monotonic()
                if remaining <= 0:
                    raise PtyTimeout(f"timed out after {bound:g}s waiting for {what}; transcript tail: "
                                     f"{text[-1500:]!r}")
                if self._ended:
                    raise PtyError(f"the child's output ended while waiting for {what}; transcript tail: "
                                   f"{text[-1500:]!r}")
                self._lock.wait(min(remaining, 0.2))

    def expect(self, needle: str | re.Pattern[str], timeout: float | None = None) -> str:
        """Wait for needle after the cursor; move the cursor past it and return the matched text (H2 (c))."""

        matched: list[str] = []

        def found(text: str) -> int | None:
            if isinstance(needle, re.Pattern):
                match = needle.search(text, self.cursor)
                if match is None:
                    return None
                matched.append(match.group(0))
                return match.end()
            index = text.find(needle, self.cursor)
            if index < 0:
                return None
            matched.append(needle)
            return index + len(needle)

        self._await(found, repr(needle if isinstance(needle, str) else needle.pattern), timeout)
        return matched[-1]

    def wait_raw(self, timeout: float | None = None) -> None:
        """Wait until the child has put the terminal in raw mode, as pterm's keyboard does (H2 (d))."""

        assert self._master is not None
        bound = self.timeout if timeout is None else timeout
        deadline = time.monotonic() + bound
        while True:
            lflag = termios.tcgetattr(self._master)[3]
            if not lflag & (termios.ICANON | termios.ECHO):
                return
            if time.monotonic() > deadline:
                raise PtyTimeout(f"the terminal was not in raw mode within {bound:g}s; transcript tail: {self.tail()!r}")
            if self.returncode() is not None:
                raise PtyError(f"the child exited before reading a key; transcript tail: {self.tail()!r}")
            time.sleep(0.02)

    # --- keys -------------------------------------------------------------------------------------------

    def send(self, keys: str) -> None:
        """Write one key or one run of text, then leave KEY_GAP so the next write is a separate read."""

        assert self._master is not None
        os.write(self._master, keys.encode("utf-8"))
        time.sleep(KEY_GAP)

    def prompt(self, text: str, timeout: float | None = None) -> None:
        """Wait for a prompt's text after the cursor and for raw mode: keys may be sent after this."""

        self.expect(text, timeout)
        self.wait_raw(timeout)

    def confirm(self, question: str, answer: bool, timeout: float | None = None) -> None:
        """Answer a pterm confirm with y or n."""

        self.prompt(question, timeout)
        self.send("y" if answer else "n")

    def type_text(self, prompt: str, value: str, timeout: float | None = None) -> None:
        """Answer a pterm text input: clear any default, type value, check its echo, then Enter.

        prompt is the input's whole prompt text: pterm renders "<prompt>: <input>", and only that line with
        value after it shows the typed value arrived, where a default could already hold value's text.
        """

        self.prompt(prompt, timeout)
        self.send(DELETE)
        if value:
            self.send(value)
            self.expect(f"{prompt}: {value}", timeout)
        self.send(ENTER)

    def accept_default(self, prompt: str, timeout: float | None = None) -> None:
        """Answer a prompt with Enter alone (a text input's default, or a blank search)."""

        self.prompt(prompt, timeout)
        self.send(ENTER)

    def highlighted(self) -> str | None:
        """The label of the item the last rendered menu highlights, after the cursor."""

        rows = _HIGHLIGHT.findall(self.cleaned(), self.cursor)
        return rows[-1].strip() if rows else None

    def select(self, prompt: str, filter_text: str, label: str, timeout: float | None = None) -> None:
        """Answer a pterm select by filter text; Enter only once the highlighted item holds label (H2 (e))."""

        self.prompt(prompt, timeout)
        self.send(filter_text)
        # The render that follows the filter echoes it; only a highlight after that echo is current.
        self.expect(f"{FILTER_PLACEHOLDER}: {filter_text}", timeout)
        bound = self.timeout if timeout is None else timeout
        deadline = time.monotonic() + bound
        while True:
            current = self.highlighted()
            if current is not None and label in current:
                break
            if time.monotonic() > deadline:
                raise PtyTimeout(f"after filtering {filter_text!r} under {prompt!r} the highlighted item is "
                                 f"{current!r}, not one holding {label!r}; transcript tail: {self.tail()!r}")
            time.sleep(0.05)
        self.send(ENTER)

    def multiselect_none(self, prompt: str, timeout: float | None = None) -> None:
        """Confirm a pterm multiselect with nothing chosen (Tab)."""

        self.prompt(prompt, timeout)
        self.send(TAB)
