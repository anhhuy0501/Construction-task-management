"""Combine Go set profiles without counting shared blocks twice."""
import re
import sys
from pathlib import Path


def combine(profiles):
    blocks = {}
    for profile in profiles:
        lines = profile.splitlines()
        if len(lines) < 2 or lines[0] != "mode: set":
            raise ValueError("Missing or invalid Go set profile")
        for line in lines[1:]:
            match = re.fullmatch(r"(.+:\d+\.\d+,\d+\.\d+) (\d+) ([01])", line)
            if not match:
                raise ValueError(f"Invalid coverage block: {line}")
            key, size, hit = match.groups()
            previous, covered = blocks.get(key, (int(size), 0))
            if previous != int(size):
                raise ValueError(f"Inconsistent block: {key}")
            blocks[key] = previous, covered | int(hit)
    total = sum(size for size, _ in blocks.values())
    if not total:
        raise ValueError("No measurable statements")
    hits = sum(size for size, hit in blocks.values() if hit)
    return blocks, hits, total


def passes(hits, total):
    return hits * 10 > total * 9


if __name__ == "__main__":
    directory = Path(sys.argv[1])
    blocks, hits, total = combine((directory / name).read_text()
                                  for name in ("tests.out", "e2e.out"))
    with (directory / "coverage.out").open("w") as output:
        print("mode: set", file=output)
        for key, (size, hit) in blocks.items():
            print(key, size, hit, file=output)
    print(f"Go statement coverage {hits / total:.4%} ({hits}/{total}). Required > 90%.")
    sys.exit(0 if passes(hits, total) else 1)
