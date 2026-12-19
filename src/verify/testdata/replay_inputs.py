"""Replay saved IR with fixed input sets. Run only on trusted local artifacts."""

import csv
from pathlib import Path
from random import Random
import subprocess
import sys

LO, HI = -(2**63), 2**63 - 1


def observe(ir, x):
    marker = "call i64 @fn0(i64 0)"
    assert ir.count(marker) == 1
    module = ir.replace(marker, f"call i64 @fn0(i64 {x})")
    proc = subprocess.run(
        ["lli", "--jit-kind=orc", "-"], input=module, text=True, capture_output=True, timeout=15
    )
    line = proc.stdout.strip()
    if proc.returncode == 0:
        assert line.startswith("i64:") and LO <= int(line[4:]) <= HI, line
        return line
    assert proc.returncode in (101, 102, 103) and line.isdigit(), proc.stderr
    return f"fault:{proc.returncode}"


def main(root):
    rand = Random(560)
    groups = {
        "uniform": [rand.randint(LO, HI) for _ in range(32)],
        "boundaries": [LO, LO + 1, -1, 0, 1, 41, HI - 1, HI],
        "targeted": [31415926],
    }
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(("mutation", "group", "x", "original", "mutant", "changed"))
    cases = sorted(root.glob("TestTranslationMutations__*/*/mutant.ll"))
    assert len(cases) == 7, "expected one fresh run of all seven mutations"
    for path in cases:
        sample(path, groups, writer)


def sample(path, groups, writer):
    name = path.parents[1].name.split("__")[1]
    good, bad = path.with_name("source.promoted.ll").read_text(), path.read_text()
    seen = []
    for group, xs in groups.items():
        for x in xs:
            a, b = observe(good, x), observe(bad, x)
            writer.writerow([name, group, x, a, b, int(a != b)])
            if a != b:
                seen.append(x)
    witnesses = {"wrongValue": 31415926, "eagerDivision": 0}
    assert seen == [witnesses.get(name, HI)], (name, seen)


if __name__ == "__main__":
    main(Path(sys.argv[1]) / "_artifacts" / "src" / "verify")
