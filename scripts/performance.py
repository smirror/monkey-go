#!/usr/bin/env python3
"""Reproducible interpreter/VM benchmark and fresh-process measurements (Linux and macOS)."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import statistics
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parents[1]
BENCH_FILES = (
    "src/conformance/performance_workloads_test.go",
    "src/conformance/performance_benchmarks_test.go",
    "src/conformance/integer_calls_benchmark_test.go",
    "scripts/performance.py",
)
BENCH_UNITS = ("ns/op", "B/op", "allocs/op")

# Independent of the observed Go output: a skipped subbenchmark emits no row.
WORKLOADS = (
    "vm_iterator_128", "vm_mixed_update_128", "vm_enum_match_128", "vm_dynamic_128",
    "short", "array_literal_256", "divrem_1000", "arithmetic_1000", "strings_200",
    "array_build_scan_256", "array_u8_build_scan_128", "array_mixed_scan_200",
    "nested_updates_200", "closure_lazy_200", "macro", "data_rows_300",
)
PHASES = ("fresh_typed", "parse", "expand", "check", "lower", "interp_execute",
          "vm_compile", "vm_execute", "vm_fresh")
REQUIRED_BENCHMARKS = frozenset({
    *(f"BenchmarkPerformanceWorkloads/{name}/{phase}" for name in WORKLOADS for phase in PHASES),
    *(f"BenchmarkPerformanceIntegerCalls/{case}" for case in ("inline", "function", "capture", "branch")),
    *(f"BenchmarkPerformanceSessions/{case}" for case in ("repl_repeat", "module_first_import", "module_cached_import")),
    *(f"BenchmarkPerformanceREPLBatch/{engine}" for engine in ("interp", "vm")),
    *(f"BenchmarkPerformanceModuleBatch/{engine}/{count}" for engine in ("interp", "vm") for count in (1, 32)),
})

ENV_OVERRIDES = {
    "GOMAXPROCS": "1",
    "GOGC": "100",
    "GOMEMLIMIT": "off",
    "GODEBUG": "",
}


def command(args, env, cwd=ROOT):
    proc = subprocess.run(
        args, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
        check=False,
    )
    if proc.returncode:
        raise RuntimeError(f"{args!r} failed ({proc.returncode}):\n{proc.stdout}")
    return proc.stdout


def fingerprint():
    digest = hashlib.sha256()
    for name in BENCH_FILES:
        digest.update(name.encode())
        digest.update((ROOT / name).read_bytes())
    return digest.hexdigest()


def cpu_name():
    if platform.system() == "Darwin":
        return subprocess.check_output(["sysctl", "-n", "machdep.cpu.brand_string"], text=True).strip()
    for line in Path("/proc/cpuinfo").read_text().splitlines():
        if line.startswith("model name"):
            return line.split(":", 1)[1].strip()
    return platform.machine()


def metadata(env, args):
    return {
        "commit": command(["git", "rev-parse", "HEAD"], env).strip(),
        "tracked_changes": bool(command(
            ["git", "status", "--porcelain", "--untracked-files=no"], env
        ).strip()),
        "comparison_key": {
            "platform": platform.platform(),
            "cpu": cpu_name(),
            "go": command(["go", "version"], env).strip(),
            "go_env": json.loads(command(
                ["go", "env", "-json", "GOOS", "GOARCH", "GOAMD64",
                 "GOARM64", "CGO_ENABLED", "GOFLAGS"], env
            )),
            "runtime": ENV_OVERRIDES,
            "workload_sha256": fingerprint(),
            "repeats": args.repeats,
            "benchtime": args.benchtime,
            "process_samples": args.process_samples,
        },
    }


def require_benchmarks(metrics, required):
    missing = sorted(name for name in required
                     if any(f"{name} {unit}" not in metrics for unit in BENCH_UNITS))
    if missing:
        raise ValueError("missing required benchmarks: " + ", ".join(missing))


def parse_benchmarks(output, repeats, prefix="BenchmarkPerformance", *, required=REQUIRED_BENCHMARKS):
    metrics = {}
    for line in output.splitlines():
        fields = line.split()
        if not fields or not fields[0].startswith(prefix):
            continue
        if len(fields) < 8 or not fields[1].isdigit():
            raise ValueError(f"invalid benchmark row: {line}")
        name = fields[0].removesuffix("-1")
        values = dict(zip(fields[3::2], fields[2::2]))
        for unit in BENCH_UNITS:
            if unit not in values:
                raise ValueError(f"missing {unit}: {line}")
            metrics.setdefault(name + " " + unit, []).append(float(values[unit]))
    require_benchmarks(metrics, required)
    if not metrics or any(len(samples) != repeats for samples in metrics.values()):
        raise ValueError("missing benchmark results or incomplete repetitions")
    return metrics


def checked_process(argv, env, expected, cwd):
    proc = subprocess.run(
        argv, env=env, cwd=cwd, stdin=subprocess.DEVNULL,
        stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, check=False,
        timeout=30,
    )
    valid = (proc.stdout.startswith("Usage: monkey ") if expected is None
             else proc.stdout == expected)
    if proc.returncode or proc.stderr or not valid:
        raise RuntimeError(
            f"unexpected CLI outcome {argv!r}: exit={proc.returncode}, "
            f"stdout={proc.stdout!r}, stderr={proc.stderr!r}"
        )


def peak_kib(output, darwin):
    if not darwin:
        return int(output.strip())
    # BSD time reports bytes. GNU time's %M already reports KiB.
    for line in output.splitlines():
        if line.endswith("maximum resident set size"):
            return int(line.split()[0]) // 1024
    raise ValueError("missing maximum resident set size")


def measure_processes(binary, directory, env, samples):
    (directory / "short.mk").write_text("print(40+2)\n")
    (directory / "data.mk").write_text(
        'let rows=["alpha,10","beta,20","gamma,30"]; let mut total=0; '
        'for i in range(100){for row in rows{let parts=row.split(","); '
        'total+=int(parts.get(1).unwrapOr("0"))}}; print(total)\n'
    )
    (directory / "lib.mk").write_text(
        'const OFFSET=40; fn add(x:i64){x+OFFSET}; {"add":add}\n'
    )
    (directory / "entry.mk").write_text(
        'let lib=import("lib.mk"); print(lib.add(2))\n'
    )
    (directory / "loop.mk").write_text("let mut sum=0;for i in range(1000){sum+=i};print(sum)\n")
    cases = [
        ("help", ["help"], None),
        ("check_short", ["check", "short.mk"], ""),
        ("check_typed_short", ["check", "--types", "short.mk"], ""),
        ("run_short", ["run", "short.mk"], "42\n"),
        ("run_typed_short", ["run", "--types", "short.mk"], "42\n"),
        ("run_vm_short", ["run", "--engine=vm", "short.mk"], "42\n"),
        ("run_interp_loop", ["run", "--types", "loop.mk"], "499500\n"),
        ("run_vm_loop", ["run", "--engine=vm", "loop.mk"], "499500\n"),
        ("run_typed_data", ["run", "--types", "data.mk"], "6000\n"),
        ("run_vm_module", ["run", "--engine=vm", "--module-root", ".", "entry.mk"], "42\n"),
        ("run_typed_module", ["run", "--types", "--module-root", ".", "entry.mk"], "42\n"),
    ]
    return measure_cases(binary, directory, env, samples, cases)


def measure_cases(binary, directory, env, samples, cases):
    metrics = {}
    darwin = platform.system() == "Darwin"
    flags_time = ["-l"] if darwin else ["-f", "%M"]
    rss_file = directory / "rss.txt"
    for name, flags, want in cases:
        argv = [str(binary), *flags]
        checked_process(argv, env, want, directory)  # warm filesystem pages
        elapsed, rss = [], []
        for _ in range(samples):
            start = time.perf_counter_ns()
            checked_process(argv, env, want, directory)
            elapsed.append((time.perf_counter_ns() - start) / 1_000_000)
            # Separate RSS sampling from wall time to exclude the launcher
            # process from the wall-time measurement.
            rss_file.unlink(missing_ok=True)
            checked_process(
                ["/usr/bin/time", *flags_time, "-o", str(rss_file), *argv],
                env, want, directory,
            )
            rss.append(peak_kib(rss_file.read_text(), darwin))
        metrics[f"CLI/{name} ms/process"] = elapsed
        metrics[f"CLI/{name} KiB/peak-RSS"] = rss
    return metrics


def median(samples):
    return statistics.median(samples)


def compare(current, baseline):
    if current["metadata"]["comparison_key"] != baseline["metadata"]["comparison_key"]:
        return "Incompatible environment or workload configuration; no comparison.", []
    if current["metadata"]["tracked_changes"] or baseline["metadata"]["tracked_changes"]:
        return "Tracked worktree changes present; no commit-to-commit comparison.", []
    if current["metrics"].keys() != baseline["metrics"].keys():
        return "Different metric sets; no comparison.", []
    changes = []
    for key, values in sorted(current["metrics"].items()):
        old = baseline["metrics"][key]
        before, after = median(old), median(values)
        if min(values) > max(old):
            status = "higher (candidate regression)"
        elif max(values) < min(old):
            status = "lower (candidate improvement)"
        else:
            status = "overlap / no clear separation"
        delta = f"{(after / before - 1) * 100:+.1f}%" if before else "n/a"
        changes.append((key, before, after, delta, status))
    return "Matched configuration. Non-overlapping sample ranges are candidates, not statistical proof.", changes


def number(value):
    return f"{value:,.3f}".rstrip("0").rstrip(".") if value % 1 else f"{value:,.0f}"


def report(data, baseline=None):
    meta = data["metadata"]
    config = meta["comparison_key"]
    lines = [
        "# Performance measurements",
        "",
        f"- Commit: `{meta['commit']}`",
        f"- Tracked changes: {meta['tracked_changes']}",
        f"- CPU: {config['cpu']}",
        f"- Platform: {config['platform']}",
        f"- Toolchain: {config['go']}",
        f"- Runtime: {config['runtime']}",
        f"- Go samples: {config['repeats']} × {config['benchtime']}; process samples: {config['process_samples']}",
        f"- Workload SHA-256: `{config['workload_sha256']}`",
        "",
        "Median and observed sample range; fresh processes use warm OS file caches.",
        "",
        "| Metric | Median | Min | Max |",
        "| --- | ---: | ---: | ---: |",
    ]
    for key, samples in sorted(data["metrics"].items()):
        lines.append(
            f"| {key} | {number(median(samples))} | {number(min(samples))} | {number(max(samples))} |"
        )
    if baseline is not None:
        message, changes = compare(data, baseline)
        lines.extend(["", "## Baseline comparison", "", message, ""])
        if changes:
            lines.extend([
                "| Metric | Baseline | Current | Change | Interpretation |",
                "| --- | ---: | ---: | ---: | --- |",
            ])
            for key, old, new, delta, status in changes:
                lines.append(f"| {key} | {number(old)} | {number(new)} | {delta} | {status} |")
    return "\n".join(lines) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--repeats", type=int, default=5)
    parser.add_argument("--benchtime", default="200ms")
    parser.add_argument("--process-samples", type=int, default=9)
    parser.add_argument("--baseline", type=Path)
    args = parser.parse_args()
    if args.repeats < 3 or args.process_samples < 3:
        parser.error("at least three samples are required")
    if platform.system() not in ("Linux", "Darwin") or not Path("/usr/bin/time").is_file():
        parser.error("process RSS measurement requires Linux or macOS with /usr/bin/time")
    env = dict(os.environ, **ENV_OVERRIDES)
    meta = metadata(env, args)
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=True)
    baseline = json.loads(args.baseline.read_text()) if args.baseline else None
    bench = command([
        "go", "test", "./src/conformance", "-run", "^TestPerformance",
        "-bench", "^BenchmarkPerformance", "-benchmem", "-cpu=1",
        f"-count={args.repeats}", f"-benchtime={args.benchtime}",
    ], env)
    (output / "go-bench.txt").write_text(bench)
    metrics = parse_benchmarks(bench, args.repeats)
    with tempfile.TemporaryDirectory(prefix="monkey-perf-") as directory:
        work = Path(directory)
        binary = work / "monkey"
        command(["go", "build", "-o", str(binary), "."], env)
        metrics.update(measure_processes(binary, work, env, args.process_samples))
    data = {"schema": 1, "metadata": meta, "metrics": metrics}
    (output / "measurements.json").write_text(json.dumps(data, indent=2) + "\n")
    summary = report(data, baseline)
    (output / "summary.md").write_text(summary)
    print(summary)


if __name__ == "__main__":
    main()
