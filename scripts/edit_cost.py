#!/usr/bin/env python3
"""Validate TestEditCost output on stdin and print Markdown tables."""

import json
import sys
from itertools import chain, product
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


def require(condition, message):
    if not condition:
        raise ValueError(message)


def impact_name(value):
    return isinstance(value, str) and bool(value)


def validated_ids(ids, units, exhaustive):
    if ids is None:
        ids = []
    require(isinstance(ids, list), "invalid impact IDs")
    require(all(map(impact_name, ids)), "invalid impact name")
    names = set(ids)
    require(len(names) == len(ids) <= units, "invalid impact count")
    require(not exhaustive or len(ids) == units, "incomplete impact list")
    return names


def impact_status(edit, state, rejected):
    if rejected:
        return "rejected"
    if state == "before":
        return "cold"
    # A rejected public edit leaves no graph for restoration.
    if (edit, state) == ("public", "restored"):
        return "cold"
    return "compared"


def validate_impact(impact, edit, state, rejected):
    status = impact_status(edit, state, rejected)
    units = impact["Units"]
    require(impact["Status"] == status, "invalid impact status")
    require(natural(units) and (units == 0) == rejected, "invalid impact unit count")
    check = validated_ids(impact["Check"], units, status == "cold")
    run = validated_ids(impact["Run"], units, status == "cold")
    skipped = validated_ids(impact["MaySkipCheck"], units - len(check), True)
    require(check.isdisjoint(skipped), "invalid impact partition")
    validate_reasons(impact["Reasons"], rejected, check, run)


def validate_reasons(reasons, rejected, check, run):
    if rejected and reasons is None:
        return
    require(isinstance(reasons, dict) and reasons.keys() == run, "invalid impact reasons")
    require(check.issubset(reasons), "missing impact reasons")


def expected_targets(rejected, mode):
    if rejected:
        return BASE
    return SUCCESS if mode == "off" else dict(SUCCESS, track=1)


def validate(row, edit, state, mode):
    change = edit if state == "edited" else "none"
    rejected = change == "public"
    require(row["Result"] == RESULTS[change], f"expected Result {RESULTS[change]}")
    if mode == "off":
        require(row.get("Impact") is None, "unexpected impact with tracking off")
    else:
        validate_impact(row["Impact"], edit, state, rejected)
    validate_costs(row, expected_targets(rejected, mode))


def validate_costs(row, targets):
    require(natural(row["Iteration"]) and natural(row["ElapsedNS"]), "invalid Iteration or ElapsedNS")
    actual = row["Targets"]
    require(actual == targets and all(map(natural, actual.values())), f"expected Targets {targets}")
    for field in ("NS", "Bytes"):
        costs = row[field]
        require(isinstance(costs, dict) and costs.keys() == targets.keys(), f"invalid {field} phases")
        require(all(map(natural, costs.values())), f"invalid {field} phase costs")


def parse(lines):
    groups = {key: {} for key in product(RESULTS, STATES, MODES)}
    for number, line in enumerate(lines, 1):
        if line.startswith("EDIT "):
            parse_edit(groups, number, line[5:])
    validate_iterations(groups)
    return groups


def parse_edit(groups, number, payload):
    try:
        row = json.loads(payload)
        key = row["Edit"], row["State"], row["Mode"]
        add_row(groups[key], key, row)
    except (KeyError, TypeError, ValueError) as error:
        raise ValueError(f"EDIT line {number}: {error}") from error


def validate_iterations(groups):
    repeats = max(map(len, groups.values()))
    require(repeats >= 2, "need at least two iterations")
    expected = set(range(repeats))
    for key, group in groups.items():
        require(group.keys() == expected, f"missing or mismatched iterations for {key}")


def add_row(group, key, row):
    validate(row, *key)
    i = row["Iteration"]
    require(i not in group, f"duplicate {key} iteration {i}")
    if group:
        first = next(iter(group.values()))
        require(first.get("Impact") == row.get("Impact"), f"inconsistent impact for {key}")
    group[i] = row


def phase_row(label, phase, rows):
    ns = median(r["NS"][phase] for r in rows)
    size = median(r["Bytes"][phase] for r in rows)
    return f"| {label} | {phase} | {len(rows)} | {ns} | {size} | {rows[0]['Targets'][phase]} |"


def impact_counts(edit, impact):
    if edit == "public":
        return "rejected | rejected"
    if not impact:
        return "— | —"
    return " | ".join(f"{len(impact[k] or [])}/{impact['Units']}" for k in ("Check", "Run"))


def edit_row(groups, edit, mode):
    before, edited, restored = (groups[edit, state, mode] for state in STATES)
    first = median(r["ElapsedNS"] for r in before.values())
    last = median(r["ElapsedNS"] for r in restored.values())
    elapsed = sorted(r["ElapsedNS"] for r in edited.values())
    size = median(sum(r["Bytes"].values()) for r in edited.values())
    counts = impact_counts(edit, edited[0].get("Impact"))
    p95 = elapsed[ceil(0.95 * len(elapsed)) - 1]
    return f"| {edit} | {mode} | {first} | {median(elapsed)} | {p95} | {last} | {size} | {counts} |"


def successful_rows(groups, mode):
    builds = (groups[edit, "edited", mode].values() for edit in RESULTS if edit != "public")
    return list(chain.from_iterable(builds))


def phase_rows(groups):
    for mode in MODES:
        rows = successful_rows(groups, mode)
        phases = SUCCESS if mode == "off" else ("track",)
        for phase in phases:
            yield phase_row(mode, phase, rows)
    rejected = list(groups["public", "edited", "off"].values())
    for phase in BASE:
        yield phase_row("off (rejected)", phase, rejected)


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
    output.extend(phase_rows(groups))
    return "\n".join(output)


if __name__ == "__main__":
    try:
        print(report(sys.stdin))
    except ValueError as error:
        sys.exit(str(error))
