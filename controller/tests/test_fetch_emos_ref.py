"""
tools/fetch_emos_ref.py tries a failed download again, and only one that can
pass by itself: three 503s from raw.githubusercontent.com failed a CI run on
2026-12-28, and nothing was wrong.
"""
from __future__ import annotations

import importlib.util
import io
import urllib.error
from pathlib import Path

import pytest

SCRIPT = Path(__file__).resolve().parents[2] / "tools" / "fetch_emos_ref.py"


@pytest.fixture
def fetch(monkeypatch):
    spec = importlib.util.spec_from_file_location("fetch_emos_ref", SCRIPT)
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    m.asked, m.slept = [], []
    monkeypatch.setattr(m.time, "sleep", m.slept.append)

    def answers(*seq):
        left = list(seq)

        def urlopen(url, timeout):
            m.asked.append(url)
            a = left.pop(0)
            if isinstance(a, Exception):
                raise a
            return io.BytesIO(a)
        monkeypatch.setattr(m.urllib.request, "urlopen", urlopen)
    m.answers = answers
    return m


def _http(code):
    return urllib.error.HTTPError("https://example.invalid/f", code, "no", {}, None)


@pytest.mark.parametrize("passing", [_http(503), _http(429), urllib.error.URLError("reset"), TimeoutError()])
def test_what_passes_is_tried_again(fetch, passing):
    fetch.answers(passing, passing, b"init.c")
    assert fetch._get("https://example.invalid/f") == b"init.c"
    assert fetch.slept == [1, 2]


def test_a_wrong_pin_fails_at_once(fetch):
    fetch.answers(_http(404))
    with pytest.raises(urllib.error.HTTPError):
        fetch._get("https://example.invalid/f")
    assert len(fetch.asked) == 1 and not fetch.slept


def test_it_gives_up_and_says_why(fetch):
    fetch.answers(*[_http(503)] * fetch.TRIES)
    with pytest.raises(urllib.error.HTTPError):
        fetch._get("https://example.invalid/f")
    assert len(fetch.asked) == fetch.TRIES
