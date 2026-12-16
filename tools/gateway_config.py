"""Write a local Switch gateway configuration overlay from the player's own data."""

import argparse
from pathlib import Path
import struct

ORIGINAL = "gateway.fallguys.oncatapult.com"
PUBLIC = "fg-gateway.openpak.org"
TITLE = "0100C3C015738000"


def field(name):
    data = name.encode("ascii")
    return struct.pack("<I", len(data)) + data + bytes(-len(data) % 4)


def configure(source, load_dir):
    import UnityPy

    env = UnityPy.load(str(source))
    objects = {obj.path_id: obj for obj in env.objects}
    if len(objects) != len(env.objects):
        raise ValueError("Expected one resources.assets file")
    original = field(ORIGINAL)
    matches = [obj for obj in objects.values()
               if obj.type.name == "MonoBehaviour" and original in obj.get_raw_data()]
    if len(matches) != 1 or matches[0].get_raw_data().count(original) != 1:
        raise ValueError("Expected one Switch gateway setting")
    obj = matches[0]
    updated = obj.get_raw_data().replace(original, field(PUBLIC))
    obj.set_raw_data(updated)
    blob = env.file.save()
    check = UnityPy.load(blob)
    saved = {item.path_id: item.get_raw_data() for item in check.objects}
    if (saved.keys() != objects.keys() or saved[obj.path_id] != updated
            or any(saved[key] != item.get_raw_data() for key, item in objects.items() if key != obj.path_id)):
        raise ValueError("Unexpected change while writing gateway configuration")
    target = load_dir / TITLE / "OpenPakGateway" / "romfs" / "Data" / "resources.assets"
    target.parent.mkdir(parents=True, exist_ok=True)
    with target.open("xb") as stream:
        stream.write(blob)
    return target


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path, help="Your Switch Data/resources.assets")
    parser.add_argument("load_dir", type=Path, help="Harbor profile load directory")
    args = parser.parse_args()
    print(configure(args.source, args.load_dir))
