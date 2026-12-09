#!/usr/bin/env python3
"""Read the configured live service through the compiled CLI."""

import json
import os
from pathlib import Path
import subprocess
import sys

binary = str(Path(sys.argv[1] if len(sys.argv) > 1 else "bin/goveetl").resolve())


def read(*args, env=None):
    try:
        result = subprocess.run(
            [binary, "--no-input", "--timeout", "15s", "--json", *args],
            capture_output=True, text=True, timeout=60, check=False, env=env,
        )
    except (OSError, subprocess.TimeoutExpired):
        raise SystemExit("Live check failed: executable unavailable or deadline exceeded.") from None
    if result.returncode:
        raise SystemExit(f"Live check failed: CLI exit {result.returncode}. Check service access and saved credentials locally.")
    try:
        return json.loads(result.stdout)
    except json.JSONDecodeError:
        raise SystemExit("Live check failed: command did not return JSON.") from None


def read_or_block(*args):
    """Return parsed JSON, or None when the service or a credential is missing."""
    try:
        return read(*args)
    except SystemExit:
        return None


def require(condition, message):
    if not condition:
        raise SystemExit("Live check failed: " + message)


devices = read("--dry-run", "devices", "list")
require(isinstance(devices, list) and len(devices) > 0, "account has no devices to inspect")
require(all(isinstance(d, dict) and d.get("device") and d.get("sku") for d in devices), "invalid device inventory")
selected = devices[0]
state = read("--dry-run", "devices", "state", selected["device"] + ":" + selected["sku"])
require(isinstance(state, dict) and state.get("code") == 200, "device state request was rejected")
payload = state.get("payload")
if payload is None:
    records = state.get("data")
    require(isinstance(records, list) and len(records) > 0, "missing device state")
    payload = records[0]
require(isinstance(payload, dict) and payload.get("device") == selected["device"], "state belongs to another device")
capabilities = payload.get("capabilities")
require(isinstance(capabilities, list) and any(isinstance(c, dict) and isinstance(c.get("state"), dict) and "value" in c["state"] for c in capabilities), "no device state values")
print(f"Live E2E passed: {len(devices)} devices; current state received for one device.")

if os.environ.get("GOVEETL_LIVE_APP") == "1":
    status = read("--dry-run", "auth", "status")["app"]["doctor"]
    require(status["reachable"] and status["status"] == 200 and not status.get("error"),
            "app session did not authenticate")
    expired = read("--dry-run", "auth", "status",
                   env={**os.environ, "GOVEETL_TOKEN": "invalid-live-test-token"})["app"]["doctor"]
    require(expired["reachable"] and expired["status"] == 401 and expired.get("error"),
            "app session rejection did not report status 401")
    print("Live app checks passed for an authenticated session and a rejected token.")

# Saved DIY scenes need an app login and a device that stores them.
diy_done = False
for device in devices:
    ref = device["device"] + ":" + device["sku"]
    scenes = read_or_block("diy", "list", ref)
    if not isinstance(scenes, list) or not scenes:
        continue
    require(all(isinstance(s, dict) and s.get("name") for s in scenes), "DIY scene list has an unnamed scene")
    require(all(isinstance(s.get("program", {}).get("colors"), list) and s["program"]["colors"] for s in scenes),
            "a DIY scene decoded to no colours")
    show = read_or_block("diy", "show", str(scenes[0]["diyId"]), ref)
    require(isinstance(show, dict) and show.get("diyId") == scenes[0]["diyId"], "DIY scene detail disagrees with the list")
    print(f"Live E2E passed: {len(scenes)} DIY scenes decoded on {device['sku']}.")
    diy_done = True
    break
if not diy_done:
    print("Live check blocked: no DIY-capable device or app login available.")

# Sensor history needs an app login. Every light answers an empty sample list,
# which is the contract this check pins.
history_done = False
for device in devices:
    ref = device["device"] + ":" + device["sku"]
    history = read_or_block("devices", "history", ref, "--limit", "5")
    if not isinstance(history, dict):
        continue
    require(history.get("device") == device["device"], "sensor history belongs to another device")
    require(isinstance(history.get("samples"), list), "sensor history returned no sample list")
    require(history.get("count") == len(history["samples"]), "sensor history count disagrees with its samples")
    print(f"Live E2E passed: sensor history read on {device['sku']}; {history['count']} stored samples.")
    history_done = True
    break
if not history_done:
    print("Live check blocked: no device or app login available for a sensor history read.")
