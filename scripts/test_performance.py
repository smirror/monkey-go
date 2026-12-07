import unittest

from performance import compare, parse_benchmarks


class PerformanceReportTests(unittest.TestCase):
    def test_parse_repeated_results(self):
        text = "\n".join(
            f"BenchmarkPerformanceWorkloads/short/parse-1 100 {n} ns/op 20 B/op 2 allocs/op"
            for n in (100, 110, 120)
        )
        rows = parse_benchmarks(text, 3)
        self.assertEqual(rows["BenchmarkPerformanceWorkloads/short/parse ns/op"], [100, 110, 120])
        self.assertEqual(rows["BenchmarkPerformanceWorkloads/short/parse B/op"], [20, 20, 20])
        with self.assertRaises(ValueError):
            parse_benchmarks(text, 4)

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
