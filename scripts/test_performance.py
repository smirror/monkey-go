from pathlib import Path
import tempfile
import unittest

import performance_pairs as pairs
from performance_pairs import paired_summary
from performance import REQUIRED_BENCHMARKS, compare, parse_benchmarks, peak_kib


def benchmark_output(names, repeats):
    return "\n".join(f"{name}-1 100 10 ns/op 20 B/op 2 allocs/op"
                     for name in sorted(names) for _ in range(repeats))


class PerformanceReportTests(unittest.TestCase):
    def test_paired_interval_preserves_order(self):
        before = list(reversed(range(12)))
        after = [x + i for i, x in enumerate(before)]
        self.assertEqual(paired_summary(before, after)[4:], (5.5, 2, 9))
        with self.assertRaises(ValueError):
            paired_summary(before, after[:-1])

    def test_peak_rss_units(self):
        self.assertEqual(peak_kib("5200\n", False), 5200)
        self.assertEqual(peak_kib("  0.1 real\n  5324800  maximum resident set size\n", True), 5200)
        with self.assertRaises(ValueError):
            peak_kib("  0.1 real\n", True)

    def test_parse_repeated_results(self):
        text = "\n".join(
            f"BenchmarkPerformanceWorkloads/short/parse-1 100 {n} ns/op 20 B/op 2 allocs/op"
            for n in (100, 110, 120)
        )
        required = {"BenchmarkPerformanceWorkloads/short/parse"}
        rows = parse_benchmarks(text, 3, required=required)
        self.assertEqual(rows["BenchmarkPerformanceWorkloads/short/parse ns/op"], [100, 110, 120])
        self.assertEqual(rows["BenchmarkPerformanceWorkloads/short/parse B/op"], [20, 20, 20])
        with self.assertRaises(ValueError):
            parse_benchmarks(text, 4, required=required)

    def test_required_case_missing_in_all_or_one_repetition(self):
        capture = "BenchmarkPerformanceIntegerCalls/capture"
        full = benchmark_output(REQUIRED_BENCHMARKS, 3)
        self.assertIn(capture + " ns/op", parse_benchmarks(full, 3))
        missing = benchmark_output(REQUIRED_BENCHMARKS - {capture}, 3)
        with self.assertRaisesRegex(ValueError, capture):
            parse_benchmarks(missing, 3)
        with self.assertRaisesRegex(ValueError, "incomplete repetitions"):
            parse_benchmarks(missing + "\n" + benchmark_output({capture}, 2), 3)

    def test_paired_required_and_optional_cases(self):
        optional = {"BenchmarkPipelineJIT/orc_process", "BenchmarkPipelineSMT/z3_process"}
        self.assertTrue(optional.isdisjoint(pairs.REQUIRED_BENCHMARKS))
        required = pairs.REQUIRED_BENCHMARKS
        text = benchmark_output(required, 1)
        metrics = parse_benchmarks(text, 1, "Benchmark", required=required)
        row = {k: v[0] for k, v in metrics.items()}
        samples = {side: [row.copy() for _ in range(pairs.ROUNDS)] for side in ("before", "after")}
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory)
            pairs.summarize(samples, output)
            self.assertTrue((output / "pairs.csv").is_file())
            extra = parse_benchmarks(benchmark_output(optional, 1), 1, "Benchmark", required=optional)
            samples["after"][0].update({k: v[0] for k, v in extra.items()})
            with self.assertRaisesRegex(ValueError, "different metric sets"):
                pairs.summarize(samples, output)
            samples["after"][0] = row.copy()
            for case in ("BenchmarkPerformanceIntegerCalls/capture", "BenchmarkPipelineJIT/lower"):
                with self.subTest(case=case):
                    incomplete = benchmark_output(required - {case}, 1)
                    with self.assertRaisesRegex(ValueError, case):
                        parse_benchmarks(incomplete, 1, "Benchmark", required=required)
                    missing = {k: v for k, v in row.items() if not k.startswith(case + " ")}
                    same = {side: [missing] * pairs.ROUNDS for side in samples}
                    with self.assertRaisesRegex(ValueError, case):
                        pairs.summarize(same, output)

    def test_comparison_requires_matching_measurements(self):
        def data(samples, cpu="cpu"):
            return {"metadata": {"comparison_key": {"cpu": cpu}, "tracked_changes": False},
                    "metrics": {"example ns/op": samples}}
        baseline = data([10, 11, 12])
        message, changes = compare(data([20, 21, 22]), baseline)
        self.assertIn("Matched", message)
        self.assertIn("candidate regression", changes[0][-1])
        self.assertIn("overlap", compare(data([11, 12, 13]), baseline)[1][0][-1])
        self.assertEqual(compare(data([20, 21, 22], "different"), baseline)[1], [])
        changed = data([20, 21, 22])
        changed["metadata"]["tracked_changes"] = True
        self.assertEqual(compare(changed, baseline)[1], [])

    def test_incomplete_benchmark_output_fails(self):
        with self.assertRaises(ValueError):
            parse_benchmarks("BenchmarkPerformanceX 10 10 ns/op", 3)


if __name__ == "__main__":
    unittest.main()
