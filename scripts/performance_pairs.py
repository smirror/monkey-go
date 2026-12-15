"""Alternate two prebuilt Monkey revisions. See src/conformance/PERFORMANCE.md."""
import argparse
import csv
import hashlib
import json
import os
from pathlib import Path
from statistics import median, variance
import tempfile

import performance as perf

BENCH = "^(BenchmarkPerformance|BenchmarkInterpreter|BenchmarkPipeline|BenchmarkRuntimeArrayStorage(Dense|Iterator|TensorBridge|Slice))"
ROUNDS = 12


def paired_summary(before, after):
    if len(before) != ROUNDS or len(after) != ROUNDS:
        raise ValueError("expected 12 matched samples")
    # Exact two-sided sign interval for a median, coverage 1 - 2*(1+12+66)/4096.
    changes = sorted(y - x for x, y in zip(before, after))
    return (median(before), median(after), variance(before), variance(after),
            median(changes), changes[2], changes[-3])


def summarize(samples, output):
    first = samples["before"][0]
    if any(row.keys() != first.keys() for side in samples.values() for row in side):
        raise ValueError("different metric sets")
    with (output / "pairs.csv").open("w", newline="") as stream:
        writer = csv.writer(stream)
        writer.writerow(["metric", "before", "after", "variance_before", "variance_after",
                         "paired_delta", "lower", "upper"])
        for key in sorted(first):
            old, new = ([row[key] for row in samples[side]] for side in ("before", "after"))
            writer.writerow([key, *paired_summary(old, new)])


def measure_cli(binary, directory, env):
    metrics = perf.measure_processes(binary, directory, env, 1)
    cases = []
    for name, source, want in [
        ("large_loop", "let mut s=0;for i in range(100000){s+=i};print(s)", "4999950000"),
        ("tensor", "print(Tensor.zeros[i64]([512,512]).sum(0).shape())", "[512]"),
        ("iterator", "print(range(5000).iter().map(fn(x){x+1}).take(4096).collect().len())", "4096"),
    ]:
        filename = name + ".mk"
        (directory / filename).write_text(source)
        cases.append((name, ["run", "--types", filename], want + "\n"))
        if name != "tensor":
            cases.append(("vm_" + name, ["run", "--engine=vm", filename], want + "\n"))
    metrics.update(perf.measure_cases(binary, directory, env, 1, cases))
    return {k: v[0] for k, v in metrics.items()}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("before", type=Path, help="prefix of .test and .cli binaries")
    parser.add_argument("after", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    env = dict(os.environ, **perf.ENV_OVERRIDES)
    args.output.mkdir(parents=True, exist_ok=False)
    samples = {"before": [], "after": []}
    binaries = {side: {ext: Path(str(getattr(args, side).resolve()) + ext)
                       for ext in (".test", ".cli")} for side in samples}
    hashes = {str(p): hashlib.sha256(p.read_bytes()).hexdigest()
              for pair in binaries.values() for p in pair.values()}
    (args.output / "binaries.json").write_text(json.dumps(hashes, indent=2))
    with tempfile.TemporaryDirectory() as work:
        for i in range(ROUNDS):
            for side in (reversed(samples) if i % 2 else samples):
                pair = binaries[side]
                bench = perf.command([str(pair[".test"]), "-test.run=^$", "-test.bench=" + BENCH,
                                      "-test.cpu=1", "-test.benchmem", "-test.benchtime=75ms"], env)
                (args.output / f"{side}-{i+1}.log").write_text(bench)
                row = {k: v[0] for k, v in perf.parse_benchmarks(bench, 1, "Benchmark").items()}
                row.update(measure_cli(pair[".cli"], Path(work), env))
                samples[side].append(row)
                (args.output / "samples.json").write_text(json.dumps(samples, indent=2))
    summarize(samples, args.output)


if __name__ == "__main__":
    main()
