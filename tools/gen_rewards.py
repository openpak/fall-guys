#!/usr/bin/env python3
"""Generate an OpenPak Rewards import JSON for Fall Guys (Switch) cosmetics.

Reads the user's own extracted Unity Addressables cosmetics options bundle
(e.g. 4e62851f336a6b26c51ab94fba03d2a4.bundle from Switch 11.6.1). Emits
deliverable entries across colour, faceplate, pattern, upper, and lower slots
with default Kudos pricing and optional --slots / --limit filters.

Usage:
    python3 gen_rewards.py \
        --bundle 4e62851f336a6b26c51ab94fba03d2a4.bundle \
        --rev switch-11.6.1 \
        --out fall-guys-rewards-import.json
"""

import argparse
import json
import re
import struct
import sys

import UnityPy

DEFAULT_PRICES = {
    "colour": 30,
    "faceplate": 30,
    "pattern": 80,
    "upper": 200,
    "lower": 200,
}

BASE_ITEMS = [
    {"slot": "upper", "game_ref": "top_none_01", "name": "No upper costume", "origin": "base", "rarity": "common", "platforms": ["switch"], "deliverable": True},
    {"slot": "lower", "game_ref": "bottom_none_01", "name": "No lower costume", "origin": "base", "rarity": "common", "platforms": ["switch"], "deliverable": True},
    {"slot": "colour", "game_ref": "colour_generic_001", "name": "Starter colour", "origin": "base", "rarity": "common", "platforms": ["switch"], "deliverable": True},
    {"slot": "faceplate", "game_ref": "face_generic_001", "name": "Starter faceplate", "origin": "base", "rarity": "common", "platforms": ["switch"], "deliverable": True},
    {"slot": "pattern", "game_ref": "pattern_generic_001", "name": "Starter pattern", "origin": "base", "rarity": "common", "platforms": ["switch"], "deliverable": True},
]

BASE_REFS = {it["game_ref"] for it in BASE_ITEMS}

KNOWN_NAMES = {
    "colour_generic_002": "Caramel",
}

SKIP_REFS = {
    "monolithic_none_01",
    "monolithic_test",
}


def read_unity_str(raw: bytes, pos: int) -> tuple[str | None, int]:
    if pos + 4 > len(raw):
        return None, pos
    n = struct.unpack_from("<i", raw, pos)[0]
    pos += 4
    if n < 0 or n > 512 or pos + n > len(raw):
        return None, pos
    s = raw[pos : pos + n].decode("utf-8", "replace")
    pos += (n + 3) & ~3
    return s, pos


def humanize(cid: str, asset_name: str | None) -> str:
    if cid in KNOWN_NAMES:
        return KNOWN_NAMES[cid]
    src = cid
    if asset_name and not asset_name.lower().startswith(("colour_", "pattern_", "faceplate_")):
        src = asset_name
    # Strip common slot / season prefixes and trailing _Top/_Bottom markers.
    src = re.sub(r"^(?:top|bottom|colour|faceplate|face|pattern)_+", "", src, flags=re.I)
    src = re.sub(r"^(?:generic|s\d+|ss\d+)_+(?:\d+_)?", "", src, flags=re.I)
    src = re.sub(r"_(?:top|bottom)(?:_(\d+))?$", lambda m: f" {m.group(1)}" if m.group(1) else "", src, flags=re.I)
    src = re.sub(r"([a-z])([A-Z])", r"\1 \2", src)
    src = re.sub(r"[_\-]+", " ", src).strip()
    if not src:
        return cid
    return " ".join(w if w.isupper() and len(w) > 1 else w.capitalize() for w in src.split())


def classify(cls: str, cid: str) -> str | None:
    if not cid or cid in SKIP_REFS or re.search(r"(?:^|_)test(?:_|$)", cid, re.I):
        return None
    if cls == "ColourOption":
        return "colour"
    if cls == "FaceplateOption":
        return "faceplate"
    if cls == "SkinPatternOption":
        return "pattern"
    if cls == "CostumeOption":
        if cid.startswith("top_"):
            return "upper"
        if cid.startswith("bottom_"):
            return "lower"
    return None


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--bundle", required=True, help="Path to extracted Fall Guys cosmetics options .bundle")
    ap.add_argument("--rev", default="switch-11.6.1", help="Catalog revision tag")
    ap.add_argument("--slots", default="all", help="Comma-separated slots (colour,faceplate,pattern,upper,lower) or 'all'")
    ap.add_argument("--limit", type=int, default=0, help="Max store items per slot (0 = unlimited)")
    ap.add_argument("--no-base", action="store_true", help="Omit the five unpriced starter base rows")
    ap.add_argument("--out", required=True, help="Output Rewards import JSON path")
    args = ap.parse_args()

    if args.slots.strip().lower() == "all":
        want_slots = set(DEFAULT_PRICES)
    else:
        want_slots = {s.strip().lower() for s in args.slots.split(",") if s.strip()}
        bad = want_slots - set(DEFAULT_PRICES)
        if bad:
            ap.error(f"unknown slots: {', '.join(sorted(bad))}")

    env = UnityPy.load(args.bundle)
    scripts = {
        obj.path_id: obj.read().m_ClassName
        for obj in env.objects
        if obj.type.name == "MonoScript"
    }

    seen: set[str] = set(BASE_REFS)
    by_slot: dict[str, list[dict]] = {s: [] for s in want_slots}

    for obj in env.objects:
        if obj.type.name != "MonoBehaviour":
            continue
        raw = bytes(obj.get_raw_data())
        if len(raw) < 32:
            continue
        cls = scripts.get(struct.unpack_from("<q", raw, 20)[0])
        if cls not in ("CostumeOption", "ColourOption", "FaceplateOption", "SkinPatternOption"):
            continue
        asset_name, p = read_unity_str(raw, 28)
        cid, _ = read_unity_str(raw, p)
        if not cid or cid in seen:
            continue
        slot = classify(cls, cid)
        if slot not in want_slots:
            continue
        seen.add(cid)
        by_slot[slot].append({
            "slot": slot,
            "game_ref": cid,
            "name": humanize(cid, asset_name),
            "origin": "store",
            "rarity": "common",
            "platforms": ["switch"],
            "deliverable": True,
            "price": DEFAULT_PRICES[slot],
        })

    items: list[dict] = []
    if not args.no_base:
        items.extend(BASE_ITEMS)

    counts: dict[str, int] = {}
    for slot in ("colour", "faceplate", "pattern", "upper", "lower"):
        if slot not in by_slot:
            continue
        entries = sorted(by_slot[slot], key=lambda x: x["game_ref"])
        if args.limit > 0:
            entries = entries[: args.limit]
        counts[slot] = len(entries)
        items.extend(entries)

    payload = {"catalog_rev": args.rev, "items": items}
    with open(args.out, "w", encoding="utf-8") as f:
        json.dump(payload, f, indent=2)
        f.write("\n")

    base_count = 0 if args.no_base else len(BASE_ITEMS)
    print(f"Wrote {len(items)} items ({base_count} base, {len(items) - base_count} store) to {args.out}: {counts}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
