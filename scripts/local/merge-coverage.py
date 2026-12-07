"""Union atomic Go coverage by source block, retaining each statement once."""

import argparse
from collections import defaultdict
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("inventory", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("profiles", type=Path, nargs="+")
    args = parser.parse_args()
    packages = set(args.inventory.read_text().splitlines())
    blocks = {}
    file_layouts = {}
    for profile in args.profiles:
        lines = profile.read_text().splitlines()
        if not lines or lines[0] != "mode: atomic":
            raise ValueError(f"{profile}: expected atomic coverage")
        current_layouts = defaultdict(set)
        for line in lines[1:]:
            location, size, hits = line.split()
            file = location.rsplit(":", 1)[0]
            if file.rsplit("/", 1)[0] not in packages:
                raise ValueError(f"coverage block outside the approved inventory: {file}")
            size, hits = int(size), int(hits)
            if size < 0 or hits < 0:
                raise ValueError(f"{location}: invalid coverage values")
            current_layouts[file].add((location, size))
            if location in blocks:
                old_size, old_hits = blocks[location]
                if old_size != size:
                    raise ValueError(f"{location}: inconsistent statement counts")
                hits = max(hits, old_hits)
            blocks[location] = size, hits
        if not current_layouts:
            raise ValueError(f"{profile}: empty coverage profile")
        for file, layout in current_layouts.items():
            if file_layouts.setdefault(file, layout) != layout:
                raise ValueError(f"{file}: incompatible source block layout")

    totals = {package: [0, 0] for package in packages}
    for location, (size, hits) in blocks.items():
        package = location.rsplit("/", 1)[0]
        totals[package][0] += size if hits else 0
        totals[package][1] += size
    missing = [p for p, (_, total) in totals.items() if not total]
    if missing:
        raise ValueError(f"packages missing executable coverage data: {missing}")
    args.output.write_text("mode: atomic\n" + "".join(
        f"{location} {size} {hits}\n" for location, (size, hits) in sorted(blocks.items())
    ))
    print("Package\tCovered\tStatements\tPercentage")
    for package, (covered, total) in sorted(totals.items()):
        print(f"{package}\t{covered}\t{total}\t{covered / total * 100:.4f}%")
    covered = sum(v[0] for v in totals.values())
    total = sum(v[1] for v in totals.values())
    print(f"Overall\t{covered}\t{total}\t{covered / total * 100:.4f}%")
    gates = {"internal/service": 90, "internal/handler": 85, "internal/repository": 80}
    for suffix, minimum in gates.items():
        c, n = next(value for package, value in totals.items() if package.endswith("/" + suffix))
        if c * 100 < minimum * n:
            print(f"FAIL {suffix}: below {minimum}%")
            return 1
    return int(covered * 100 < 80 * total)


if __name__ == "__main__":
    raise SystemExit(main())
