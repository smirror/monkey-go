#!/usr/bin/env python3
"""Validate TestEditCost output on stdin and print Markdown tables."""

import json
import sys
from itertools import product
from math import ceil
from statistics import median

RESULTS = {
    "none": "i64:32", "comment": "i64:32", "leaf": "i64:42", "shared": "i64:34",
    "public": "type:right.mk:2:40:cannot assign i64 to String",
}
STATES = ("before", "edited", "restored")
MODES = ("off", "module", "definition")
BASE = {"setup": 1, "load": 5, "parse": 5, "check": 5}
SUCCESS = dict(BASE, compile=5, startup=1)


def natural(value):
    return type(value) is int and value >= 0


def validate_ids(ids, units, cold):
    if not isinstance(ids, list):
        raise ValueError("invalid impact IDs")
    if not all(isinstance(i, str) and i for i in ids):
        raise ValueError("invalid impact name")
    if len(set(ids)) != len(ids) or len(ids) > units:
        raise ValueError("invalid impact count")
    if cold and len(ids) != units:
        raise ValueError("incomplete cold build")


def validate_impact(impact, edit, state, rejected):
    cold = state == "before" or (edit == "public" and state == "restored")
    status = "rejected" if rejected else "cold" if cold else "compared"
    units = impact["Units"]
    if impact["Status"] != status:
        raise ValueError("invalid impact status")
    if not natural(units) or (units == 0) != rejected:
        raise ValueError("invalid impact unit count")
    for field in ("Check", "Run"):
        ids = impact[field]
        validate_ids([] if ids is None else ids, units, cold)
    validate_reasons(impact, rejected)


def validate_reasons(impact, rejected):
    reasons = impact["Reasons"]
    if rejected and reasons is None:
        return
    if not isinstance(reasons, dict) or set(reasons) != set(impact["Run"] or []):
        raise ValueError("invalid impact reasons")
    if not set(impact["Check"] or []).issubset(reasons):
        raise ValueError("missing impact reasons")


def validate(row, edit, state, mode):
    change = edit if state == "edited" else "none"
    rejected = change == "public"
    if row["Result"] != RESULTS[change]:
        raise ValueError(f"expected Result {RESULTS[change]}")
    targets = BASE.copy() if rejected else SUCCESS.copy()
    if mode != "off":
        validate_impact(row["Impact"], edit, state, rejected)
        if not rejected:
            targets["track"] = 1
    elif row.get("Impact") is not None:
        raise ValueError("unexpected impact with tracking off")
    validate_costs(row, targets)


def validate_costs(row, targets):
    if not natural(row["Iteration"]) or not natural(row["ElapsedNS"]):
        raise ValueError("invalid Iteration or ElapsedNS")
    if row["Targets"] != targets or not all(map(natural, row["Targets"].values())):
        raise ValueError(f"expected Targets {targets}")
    for field in ("NS", "Bytes"):
        costs = row[field]
        if not isinstance(costs, dict) or costs.keys() != targets.keys():
            raise ValueError(f"invalid {field} phases")
        if not all(map(natural, costs.values())):
            raise ValueError(f"invalid {field} phase costs")


def parse(lines):
    groups = {key: {} for key in product(RESULTS, STATES, MODES)}
    for number, line in enumerate(lines, 1):
        if not line.startswith("EDIT "):
            continue
        try:
            row = json.loads(line[5:])
            key = row["Edit"], row["State"], row["Mode"]
            add_row(groups[key], key, row)
        except (KeyError, TypeError, ValueError) as error:
            raise ValueError(f"EDIT line {number}: {error}") from error
    repeats = max(map(len, groups.values()))
    if repeats < 2:
        raise ValueError("need at least two iterations")
    expected = set(range(repeats))
    for key, group in groups.items():
        if group.keys() != expected:
            raise ValueError(f"missing or mismatched iterations for {key}")
    return groups


def add_row(group, key, row):
    validate(row, *key)
    i = row["Iteration"]
    if i in group:
        raise ValueError(f"duplicate {key} iteration {i}")
    if group and next(iter(group.values())).get("Impact") != row.get("Impact"):
        raise ValueError(f"inconsistent impact for {key}")
    group[i] = row


def phase_row(label, phase, rows):
    ns = median(r["NS"][phase] for r in rows)
    size = median(r["Bytes"][phase] for r in rows)
    return f"| {label} | {phase} | {len(rows)} | {ns} | {size} | {rows[0]['Targets'][phase]} |"


def edit_row(groups, edit, mode):
    before, edited, restored = (groups[edit, state, mode].values() for state in STATES)
    first = median(r["ElapsedNS"] for r in before)
    last = median(r["ElapsedNS"] for r in restored)
    elapsed = sorted(r["ElapsedNS"] for r in edited)
    size = median(sum(r["Bytes"].values()) for r in edited)
    impact = groups[edit, "edited", mode][0].get("Impact")
    counts = "— | —"
    if edit == "public":
        counts = "rejected | rejected"
    elif impact:
        counts = " | ".join(f"{len(impact[k] or [])}/{impact['Units']}" for k in ("Check", "Run"))
    p95 = elapsed[ceil(0.95 * len(elapsed)) - 1]
    return f"| {edit} | {mode} | {first} | {median(elapsed)} | {p95} | {last} | {size} | {counts} |"


def report(lines):
    groups = parse(lines)
    n = len(next(iter(groups.values())))
    output = [
        f"{n} iterations per group. Elapsed ns (p95 nearest rank); bytes summed across phases per build.",
        "",
        "| Edit | Mode | Before p50 | Edited p50 | Edited p95 | Restored p50 | Edited bytes p50 | Check/total | Run/total |",
        "|---|---|---:|---:|---:|---:|---:|---:|---:|",
    ]
    for edit, mode in product(RESULTS, MODES):
        output.append(edit_row(groups, edit, mode))

    output.extend([
        "", "Edited phases (pooled successful builds unless marked rejected)", "",
        "| Mode | Phase | Samples | ns p50 | Bytes p50 | Targets/build |",
        "|---|---|---:|---:|---:|---:|",
    ])
    for mode in MODES:
        rows = [r for edit in RESULTS if edit != "public" for r in groups[edit, "edited", mode].values()]
        for phase in SUCCESS if mode == "off" else ("track",):
            output.append(phase_row(mode, phase, rows))
    rejected = list(groups["public", "edited", "off"].values())
    for phase in BASE:
        output.append(phase_row("off (rejected)", phase, rejected))
    return "\n".join(output)


if __name__ == "__main__":
    try:
        print(report(sys.stdin))
    except ValueError as error:
        sys.exit(str(error))
