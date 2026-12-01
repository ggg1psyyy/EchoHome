"""
Settings save on a new database and on ones released controllers made.

Upgraded and fresh databases differ: each keeps the defaults its own release
seeded. EchoMuse 2.28.0-ea.2 and ea.3, and EchoHome 3.0.0-ea.8, could not
save Fleet Config on a fresh database while every upgraded one could, so the
house Echoes never showed it. The
fixtures come from the released code (tools/make_db_fixture.py says why) and
are saved through the real handlers.
"""

import asyncio
import json
import sqlite3
from pathlib import Path

import pytest

pytest.importorskip("aiohttp")
from aiohttp.test_utils import make_mocked_request  # noqa: E402

import em_config_sections  # noqa: E402
import em_db  # noqa: E402
import em_routes_config as fleet  # noqa: E402
import em_routes_devices as devices  # noqa: E402

FIXTURES = sorted((Path(__file__).parent / "fixtures/db").glob("*.sql"))
ECHO = "fixture-echo"


def test_the_fixtures_are_there():
    names = {f.stem for f in FIXTURES}
    assert {"controller-ea-v3.0.0-ea.7", "controller-ea-v3.0.0-ea.8"} <= names


@pytest.fixture(params=[None, *FIXTURES], ids=lambda f: f.stem if f else "new")
def database(request, tmp_path, monkeypatch):
    path = tmp_path / "echomuse.db"
    if request.param:
        con = sqlite3.connect(path)
        con.executescript(request.param.read_text())
        con.close()
    em_db.init(str(path))
    if not request.param:
        em_db.register_new_device(ECHO, "192.0.2.20", "v0.0.0")
        em_db.approve_device(ECHO, "Fixture")

    monkeypatch.setattr(fleet.em_state, "devices", {})


def _call(handler, method, body=None):
    req = make_mocked_request(method, "/", match_info={"id": ECHO})

    async def _json():
        return dict(body)
    req.json = _json
    resp = asyncio.run(handler.__wrapped__(req))
    return resp.status, json.loads(resp.text)


def test_the_schema_is_current_and_the_echo_is_kept(database):
    row = em_db._q1("SELECT value FROM system_config WHERE key = 'schema_version'")
    assert int(row["value"]) == len(em_db.MIGRATIONS)
    assert em_db.get_device(ECHO)["label"] == "Fixture"


def test_fleet_settings_save(database):
    _, cfg = _call(fleet._get_global_config, "GET")
    for want in (not cfg["aecEnabled"], cfg["aecEnabled"]):
        status, body = _call(fleet._post_global_config, "POST",
                             {**cfg, "aecEnabled": want})
        assert status == 200, body
        assert em_db.get_global_device_config()["aecEnabled"] is want


@pytest.mark.parametrize("sections", [["microphones"], list(em_config_sections.SECTION_IDS)],
                         ids=["one-section", "every-section"])
def test_one_echos_settings_save(database, sections):
    cfg = em_db.get_effective_device_config(ECHO)
    want = not cfg["aecEnabled"]
    status, body = _call(devices._post_device_config, "POST",
                         {**cfg, "config_sections": sections, "aecEnabled": want})
    assert status == 200, body
    assert em_db.get_effective_device_config(ECHO)["aecEnabled"] is want
    assert em_db.get_global_device_config()["aecEnabled"] is not want
