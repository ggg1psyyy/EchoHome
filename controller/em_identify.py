"""
em_identify.py — "which Echo is this?": the dashboard's Identify action (#860)
==========================================================================

Asks one Echo to take its whole ring so a person standing among several can
match a dashboard row to the device in front of them. After 30 s it chimes as
well for 15 (`identify_sound`), for an Echo that is out of sight; a press of its
action button ends it at any time.

The ring work is the firmware's. On an `identify` message it takes a top layer
above every other ring owner (turns, replies, the mute ring, the volume arc,
the link pulse) and holds it for a time of its own, so there is nothing here
to refuse for being muted or busy, no animation to choose and no dead-man to
send. The mute button's own LED is a separate GPIO and keeps showing mute.

There is no fallback. Firmware that does not announce `identify_ring` cannot do
it, and the dashboard shows the control disabled with that reason: sending
`led_anim` instead would share a layer with turns and replies, which paint
over it.

The route in em_routes_devices asks `decide()`, which is pure, and acts only on
`OK`. The Echo says when it starts and ends (`identify_state`); firmware from
before that says nothing, and the dashboard goes by its own timer.
"""

from __future__ import annotations

import em_events

OK = "ok"
NOT_CONNECTED = "not_connected"
NO_IDENTIFY = "no_identify_ring"

# How long it lasts. The device owns the timer; this is only what the dashboard
# shows while it runs. Keep DURATION_S equal to `identifyDuration` in
# device/internal/server/identify.go. Firmware without `identify_sound` flashes
# for RING_ONLY_S and makes no sound.
DURATION_S = 45
RING_ONLY_S = 30


def seconds(capabilities) -> int:
    """How long an Echo announcing these capabilities identifies itself."""
    return DURATION_S if "identify_sound" in (capabilities or []) else RING_ONLY_S


# What the dashboard may say for each refusal, so the route and the button
# cannot drift apart.
MESSAGES = {
    NOT_CONNECTED: "This Echo is not connected.",
    NO_IDENTIFY:   "This Echo's firmware cannot flash its ring on request.",
}

STATUS = {OK: 200, NOT_CONNECTED: 409, NO_IDENTIFY: 409}


def decide(*, connected: bool, identify_ring_capable: bool) -> str:
    """Whether Identify may be sent to this Echo, and if not, why."""
    if not connected:
        return NOT_CONNECTED
    if not identify_ring_capable:
        return NO_IDENTIFY
    return OK


async def on_identify_state(device, msg: dict) -> None:
    """em_controller's handler for identify_state: whether the Echo is
    identifying itself, which its own button can end."""
    if not isinstance(msg.get("active"), bool):
        return
    device.identifying = msg["active"]
    await em_events.push({"type": "device_update", "device_id": device.device_id,
                          "state": {"identifying": device.identifying}})
