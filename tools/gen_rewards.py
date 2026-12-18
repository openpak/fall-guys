#!/usr/bin/env python3
"""Generate an OpenPak Rewards import JSON for Fall Guys (Switch) cosmetics,
and optionally extract 320x320 transparent RGBA PNG preview art from the local
Switch Addressables SpriteAtlas bundles and embedded colour/faceplate palettes.

Reads the user's own extracted Unity Addressables cosmetics options bundle
(e.g. 4e62851f336a6b26c51ab94fba03d2a4.bundle from Switch 11.6.1), and optionally
the ATL_UI_Costumes and ATL_UI_Patterns SpriteAtlas bundles.

Usage:
    python3 gen_rewards.py \
        --bundle 4e62851f336a6b26c51ab94fba03d2a4.bundle \
        --rev switch-11.6.1 \
        --out fall-guys-rewards-import.json \
        [--atlas-costumes de6903dc23bad551a1b008750e02d643.bundle \
         --atlas-patterns 49a97da9b6436f7e347961dc7278f085.bundle \
         --out-art /path/to/art --contact-sheet sheet.png]
"""

import argparse
import hashlib
import json
import os
import re
import struct
import sys

import UnityPy

GAME_ID = "fall-guys"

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

SLUG_RE = re.compile(r"[^a-z0-9]+")


def game_item_id(game: str, slot: str, ref: str) -> str:
    slug = SLUG_RE.sub("-", ref.lower()).strip("-")
    iid = f"{game}-{slot}-{slug}"
    if len(iid) > 63 or not slug:
        h = hashlib.sha1(f"{game}\x00{slot}\x00{ref}".encode()).hexdigest()[:8]
        iid = iid[:54].rstrip("-") + "-" + h
    return iid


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
    src = re.sub(r"^(?:top|bottom|colour|faceplate|face|pattern)_+", "", src, flags=re.I)
    src = re.sub(r"^(?:generic|s\d+|ss\d+)_+(?:\d+_)?", "", src, flags=re.I)
    src = re.sub(r"_(?:top|bottom)(?:_(\d+))?$", lambda m: f" {m.group(1)}" if m.group(1) else "", src, flags=re.I)
    src = re.sub(r"([a-z])([A-Z])", r"\1 \2", src)
    src = re.sub(r"[_\-]+", " ", src).strip()
    if not src:
        return cid[:80]
    return " ".join(w if w.isupper() and len(w) > 1 else w.capitalize() for w in src.split())[:80]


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


def f2u8(v: float) -> int:
    if v != v:
        return 0
    return max(0, min(255, int(round(v * 255.0))))


def square_png(img, size: int = 320, pad: int = 16):
    from PIL import Image

    img = img.convert("RGBA")
    bbox = img.getbbox()
    if bbox:
        img = img.crop(bbox)
    max_dim = size - 2 * pad
    scale = min(max_dim / max(1, img.width), max_dim / max(1, img.height))
    nw = max(1, int(round(img.width * scale)))
    nh = max(1, int(round(img.height * scale)))
    img = img.resize((nw, nh), Image.LANCZOS)
    canvas = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    canvas.paste(img, ((size - nw) // 2, (size - nh) // 2), img)
    return canvas


def render_colour_swatch(c1, c2, size: int = 320):
    from PIL import Image, ImageDraw

    # Draw at 2x for smooth anti-aliasing.
    s = size * 2
    pad = 40
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    mask = Image.new("L", (s, s), 0)
    ImageDraw.Draw(mask).ellipse((pad, pad, s - pad, s - pad), fill=255)
    fill = Image.new("RGBA", (s, s), (*c1, 255))
    ImageDraw.Draw(fill).polygon([(s, 0), (s, s), (0, s)], fill=(*c2, 255))
    img.paste(fill, (0, 0), mask)
    ImageDraw.Draw(img).ellipse((pad, pad, s - pad, s - pad), outline=(255, 255, 255, 220), width=14)
    return img.resize((size, size), Image.LANCZOS)


def render_faceplate_swatch(rgb, size: int = 320):
    from PIL import Image, ImageDraw

    s = size * 2
    img = Image.new("RGBA", (s, s), (0, 0, 0, 0))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle((70, 140, s - 70, s - 140), radius=160, fill=(*rgb, 255), outline=(255, 255, 255, 220), width=14)
    lum = 0.299 * rgb[0] + 0.587 * rgb[1] + 0.114 * rgb[2]
    eye = (255, 255, 255, 240) if lum < 60 else (28, 28, 36, 240)
    d.rounded_rectangle((215, 245, 265, 395), radius=24, fill=eye)
    d.rounded_rectangle((s - 265, 245, s - 215, 395), radius=24, fill=eye)
    return img.resize((size, size), Image.LANCZOS)


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--bundle", required=True, help="Path to extracted Fall Guys cosmetics options .bundle")
    ap.add_argument("--rev", default="switch-11.6.1", help="Catalog revision tag")
    ap.add_argument("--slots", default="all", help="Comma-separated slots (colour,faceplate,pattern,upper,lower) or 'all'")
    ap.add_argument("--limit", type=int, default=0, help="Max store items per slot (0 = unlimited)")
    ap.add_argument("--no-base", action="store_true", help="Omit the five unpriced starter base rows")
    ap.add_argument("--out", required=True, help="Output Rewards import JSON path")
    ap.add_argument("--atlas-costumes", help="Path to ATL_UI_Costumes SpriteAtlas .bundle (for upper/lower previews)")
    ap.add_argument("--atlas-patterns", help="Path to ATL_UI_Patterns SpriteAtlas .bundle (for pattern previews)")
    ap.add_argument("--out-art", help="Output directory for 320x320 PNG previews and manifest.json")
    ap.add_argument("--contact-sheet", help="Optional output path for a contact-sheet PNG")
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
    art_meta: dict[str, dict] = {}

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
        cid, p2 = read_unity_str(raw, p)
        if not cid:
            continue
        if cls in ("CostumeOption", "SkinPatternOption"):
            _, q = read_unity_str(raw, p2 + 4)
            _, q2 = read_unity_str(raw, q + 8)
            sub, _ = read_unity_str(raw, q2)
            if sub:
                art_meta[cid] = {"kind": "sprite", "sprite": sub}
        elif cls == "ColourOption" and p2 + 28 + 32 <= len(raw):
            f = struct.unpack_from("<8f", raw, p2 + 28)
            art_meta[cid] = {"kind": "colour", "c1": (f2u8(f[0]), f2u8(f[1]), f2u8(f[2])), "c2": (f2u8(f[4]), f2u8(f[5]), f2u8(f[6]))}
        elif cls == "FaceplateOption" and p2 + 40 + 16 <= len(raw):
            f = struct.unpack_from("<4f", raw, p2 + 40)
            art_meta[cid] = {"kind": "faceplate", "rgb": (f2u8(f[0]), f2u8(f[1]), f2u8(f[2]))}

        if cid in seen:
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

    os.makedirs(os.path.dirname(os.path.abspath(args.out)), exist_ok=True)
    with open(args.out, "w", encoding="utf-8") as f:
        json.dump({"catalog_rev": args.rev, "items": items}, f, indent=2)
        f.write("\n")

    base_count = 0 if args.no_base else len(BASE_ITEMS)
    print(f"Wrote {len(items)} items ({base_count} base, {len(items) - base_count} store) to {args.out}: {counts}")

    if args.out_art:
        from PIL import Image
        from UnityPy.export import SpriteHelper

        def load_atlas(apath: str):
            bname = os.path.basename(apath)
            aenv = UnityPy.load(apath)
            tex_cache: dict[int, Image.Image] = {}
            rd_map: dict = {}
            for o in aenv.objects:
                if o.type.name == "SpriteAtlas":
                    at = o.read()
                    for k, v in at.m_RenderDataMap:
                        rd_map[k] = v

            def get_tex(sd, rd):
                tid = rd.texture.path_id
                im = tex_cache.get(tid)
                if im is None:
                    im = SpriteHelper.get_image(sd, rd.texture, rd.alphaTexture)
                    tex_cache[tid] = im
                return im

            out_map = {}
            for o in aenv.objects:
                if o.type.name != "Sprite":
                    continue
                sd = o.read()
                rd = rd_map.get(sd.m_RenderDataKey) or sd.m_RD
                out_map[sd.m_Name.lower()] = (bname, sd, rd, get_tex)
            return out_map

        def crop_sprite(sd, rd, get_tex) -> Image.Image:
            orig = get_tex(sd, rd)
            r = rd.textureRect
            im = orig.crop((r.x, r.y, r.x + r.width, r.y + r.height))
            st = SpriteHelper.SpriteSettings(rd.settingsRaw)
            if st.packed == 1:
                rot = st.packingRotation
                if rot == SpriteHelper.SpritePackingRotation.kSPRFlipHorizontal:
                    im = im.transpose(Image.Transpose.FLIP_LEFT_RIGHT)
                elif rot == SpriteHelper.SpritePackingRotation.kSPRFlipVertical:
                    im = im.transpose(Image.Transpose.FLIP_TOP_BOTTOM)
                elif rot == SpriteHelper.SpritePackingRotation.kSPRRotate180:
                    im = im.transpose(Image.Transpose.ROTATE_180)
                elif rot == SpriteHelper.SpritePackingRotation.kSPRRotate90:
                    im = im.transpose(Image.Transpose.ROTATE_270)
            return im.transpose(Image.Transpose.FLIP_TOP_BOTTOM)

        sprites: dict[str, tuple] = {}
        for apath in (args.atlas_costumes, args.atlas_patterns):
            if apath:
                sprites.update(load_atlas(apath))

        os.makedirs(args.out_art, exist_ok=True)
        manifest = {}
        tiles = []
        missing = 0
        for it in items:
            cid = it["game_ref"]
            slot = it["slot"]
            meta = art_meta.get(cid)
            img = None
            src_info = {}
            if meta is None:
                missing += 1
                continue
            if meta["kind"] == "colour":
                img = render_colour_swatch(meta["c1"], meta["c2"])
                src_info = {"source": "palette-swatch"}
            elif meta["kind"] == "faceplate":
                img = render_faceplate_swatch(meta["rgb"])
                src_info = {"source": "faceplate-swatch"}
            elif meta["kind"] == "sprite":
                hit = sprites.get(meta["sprite"].lower())
                if hit is None:
                    missing += 1
                    continue
                bname, sd, rd, get_tex = hit
                img = square_png(crop_sprite(sd, rd, get_tex))
                src_info = {"bundle": bname, "sprite": sd.m_Name}
            iid = game_item_id(GAME_ID, slot, cid)
            out_png = os.path.join(args.out_art, f"{iid}.png")
            img.save(out_png, compress_level=6)
            if len(tiles) < 256:
                tiles.append(img)
            manifest[iid] = {
                "game_ref": cid,
                "slot": slot,
                "name": it["name"],
                "origin": it["origin"],
                "price": it.get("price"),
                "png": out_png,
                **src_info,
            }
        with open(os.path.join(args.out_art, "manifest.json"), "w", encoding="utf-8") as f:
            json.dump(manifest, f, indent=2)
            f.write("\n")
        print(f"Extracted {len(manifest)}/{len(items)} preview PNGs to {args.out_art} (missing={missing})")

        if args.contact_sheet and tiles:
            cols = 16
            rows_n = (len(tiles) + cols - 1) // cols
            cell = 96
            sheet = Image.new("RGBA", (cols * cell, rows_n * cell), (32, 36, 44, 255))
            for idx, im in enumerate(tiles):
                thumb = im.resize((cell - 8, cell - 8), Image.LANCZOS)
                r, c = divmod(idx, cols)
                sheet.paste(thumb, (c * cell + 4, r * cell + 4), thumb)
            os.makedirs(os.path.dirname(os.path.abspath(args.contact_sheet)), exist_ok=True)
            sheet.save(args.contact_sheet)
            print(f"Wrote contact sheet (first {len(tiles)} items) to {args.contact_sheet}")

    return 0


if __name__ == "__main__":
    sys.exit(main())
