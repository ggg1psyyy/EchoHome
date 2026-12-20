"""
em_api's error middleware: every route's last line of defence.

An AuthError becomes its own response, aiohttp's HTTP exceptions pass
through untouched, and anything else is logged and answered with one
generic 500 in the API's error shape, never a traceback to the browser.
"""

import asyncio
import json
import logging

import pytest

pytest.importorskip("aiohttp")
from aiohttp import web  # noqa: E402
from aiohttp.test_utils import make_mocked_request  # noqa: E402

import em_api  # noqa: E402
import em_auth  # noqa: E402


def _run(handler):
    req = make_mocked_request("GET", "/api/thing")
    return asyncio.run(em_api._error_middleware(req, handler))


def test_an_auth_error_is_its_own_response():
    async def handler(_request):
        raise em_auth.AuthError("forbidden", "Admin access required", 403)
    resp = _run(handler)
    assert resp.status == 403
    assert json.loads(resp.text) == {"error": "Admin access required", "code": "forbidden"}


def test_an_http_exception_passes_through():
    async def handler(_request):
        raise web.HTTPNotFound()
    with pytest.raises(web.HTTPNotFound):
        _run(handler)


def test_anything_else_is_one_logged_500(caplog):
    async def handler(_request):
        raise RuntimeError("secret detail")
    with caplog.at_level(logging.ERROR):
        resp = _run(handler)
    assert resp.status == 500
    body = json.loads(resp.text)
    assert body == {"error": "An internal error occurred", "code": "internal_error"}
    assert "secret detail" not in resp.text
    assert "Unhandled error in GET /api/thing" in caplog.text


def test_a_good_response_is_untouched():
    async def handler(_request):
        return web.Response(text="ok")
    assert _run(handler).text == "ok"
