#!/usr/bin/env python3
"""Validate and compare Monkey performance measurement artifacts."""
import argparse
import json
import math
from pathlib import Path
import statistics

UNITS = {"ns/op", "B/op", "allocs/op", "ms/process", "KiB/peak-RSS"}


def validate(data):
    if not isinstance(data, dict) or type(data.get("schema")) is not int or data["schema"] != 1:
        raise ValueError("unsupported measurement schema")
    meta = data.get("metadata")
    metrics = data.get("metrics")
    if not isinstance(meta, dict) or not isinstance(metrics, dict) or not metrics:
        raise ValueError("missing metadata or metrics")
    if meta.get("tracked_changes") is not False:
        raise ValueError("comparison requires clean tracked worktrees")
    if not isinstance(meta.get("commit"), str) or not meta["commit"]:
        raise ValueError("missing commit")
    config = meta.get("comparison_key")
    required = {"platform", "cpu", "go", "go_env", "runtime",
                "workload_sha256", "repeats", "benchtime", "process_samples"}
    if not isinstance(config, dict) or not required <= config.keys():
        raise ValueError("incomplete comparison configuration")
    for name in ("repeats", "process_samples"):
        count = config[name]
        if type(count) is not int or count < 3:
            raise ValueError("invalid sample count")
    for name in ("platform", "cpu", "go", "workload_sha256", "benchtime"):
        if not isinstance(config[name], str) or not config[name]:
            raise ValueError(f"invalid configuration: {name}")
    for name in ("go_env", "runtime"):
        if not isinstance(config[name], dict):
            raise ValueError(f"invalid configuration: {name}")
    for key, samples in metrics.items():
        if not isinstance(key, str) or " " not in key:
            raise ValueError("invalid metric name")
        name, unit = key.rsplit(" ", 1)
        if unit not in UNITS or not name:
            raise ValueError(f"invalid metric unit: {key}")
        is_process = name.startswith("CLI/")
        if is_process != (unit in {"ms/process", "KiB/peak-RSS"}):
            raise ValueError(f"inconsistent metric family: {key}")
        expected = config["process_samples" if is_process else "repeats"]
        if not isinstance(samples, list) or len(samples) != expected:
            raise ValueError(f"incomplete repetitions: {key}")
        if any(type(v) not in (int, float) or not math.isfinite(v) or v < 0
               for v in samples):
            raise ValueError(f"invalid sample: {key}")


def compare_artifacts(baseline, current, budgets):
    validate(baseline)
    validate(current)
    if baseline["metadata"]["comparison_key"] != current["metadata"]["comparison_key"]:
        raise ValueError("incompatible measurement configurations")
    if baseline["metrics"].keys() != current["metrics"].keys():
        raise ValueError("different metric sets")
    rows = []
    for key, old in sorted(baseline["metrics"].items()):
        new = current["metrics"][key]
        before, after = statistics.median(old), statistics.median(new)
        change = (after / before - 1) * 100 if before else None
        disjoint = min(new) > max(old)
        budget = budgets.get(key.rsplit(" ", 1)[1])
        regression = disjoint and budget is not None and (
            (change is None and after > 0) or (change is not None and change > budget)
        )
        status = ("regression" if regression else "candidate increase" if disjoint
                  else "candidate decrease" if max(new) < min(old) else "overlap")
        rows.append((key, before, after, change, status))
    return rows


def parse_budgets(items):
    budgets = {}
    for item in items:
        unit, sep, value = item.partition("=")
        if not sep or unit not in UNITS or unit in budgets:
            raise ValueError(f"invalid or duplicate budget: {item}")
        percentage = float(value)
        if not math.isfinite(percentage) or percentage < 0:
            raise ValueError(f"invalid budget: {item}")
        budgets[unit] = percentage
    return budgets


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path)
    parser.add_argument("current", type=Path)
    parser.add_argument("--budget", action="append", default=[], metavar="UNIT=PERCENT")
    args = parser.parse_args(argv)
    try:
        budgets = parse_budgets(args.budget)
        baseline = json.loads(args.baseline.read_text())
        current = json.loads(args.current.read_text())
        rows = compare_artifacts(baseline, current, budgets)
    except (ValueError, OSError, OverflowError) as exc:
        print(f"Comparison unavailable: {exc}")
        return 2
    print("Metric | Baseline median | Current median | Change | Status")
    for key, before, after, change, status in rows:
        delta = "n/a" if change is None else f"{change:+.2f}%"
        print(f"{key} | {before:g} | {after:g} | {delta} | {status}")
    return int(any(row[-1] == "regression" for row in rows))


if __name__ == "__main__":
    raise SystemExit(main())
