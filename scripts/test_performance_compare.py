import copy
import json
import tempfile
import unittest
from pathlib import Path

from performance_compare import compare_artifacts, main, parse_budgets


def artifact(samples):
    return {
        "schema": 1,
        "metadata": {
            "commit": "example",
            "tracked_changes": False,
            "comparison_key": {
                "platform": "linux", "cpu": "cpu", "go": "go",
                "go_env": {}, "runtime": {}, "workload_sha256": "hash",
                "repeats": 3, "benchtime": "100ms", "process_samples": 3,
            },
        },
        "metrics": {"BenchmarkExample B/op": samples},
    }


class ArtifactComparisonTests(unittest.TestCase):
    def test_report_only_and_budget(self):
        baseline, current = artifact([100, 100, 101]), artifact([120, 121, 122])
        self.assertEqual(compare_artifacts(baseline, current, {})[0][-1], "candidate increase")
        self.assertEqual(compare_artifacts(baseline, current, {"B/op": 10})[0][-1], "regression")
        self.assertEqual(compare_artifacts(baseline, current, {"B/op": 30})[0][-1], "candidate increase")
        self.assertEqual(compare_artifacts(baseline, artifact([100, 130, 140]), {"B/op": 10})[0][-1], "overlap")

    def test_zero_baseline(self):
        row = compare_artifacts(artifact([0, 0, 0]), artifact([1, 1, 1]), {"B/op": 100})[0]
        self.assertIsNone(row[-2])
        self.assertEqual(row[-1], "regression")

    def test_invalid_and_incompatible(self):
        baseline = artifact([1, 2, 3])
        for samples in ([1, 2], [1, 2, -1], [1, 2, float("nan")], [1, 2, True]):
            with self.assertRaises(ValueError):
                compare_artifacts(baseline, artifact(samples), {})
        for mutate in (
            lambda a: a.update(schema=2),
            lambda a: a["metadata"].update(tracked_changes=True),
            lambda a: a["metadata"]["comparison_key"].update(cpu="different"),
            lambda a: a["metrics"].update({"new ns/op": [1, 2, 3]}),
        ):
            other = copy.deepcopy(baseline)
            mutate(other)
            with self.assertRaises(ValueError):
                compare_artifacts(baseline, other, {})

    def test_cli_status(self):
        with tempfile.TemporaryDirectory() as d:
            old, new = Path(d) / "old.json", Path(d) / "new.json"
            old.write_text(json.dumps(artifact([10, 10, 10])))
            new.write_text(json.dumps(artifact([20, 20, 20])))
            args = [str(old), str(new)]
            self.assertEqual(main(args), 0)
            self.assertEqual(main(args + ["--budget", "B/op=10"]), 1)
            self.assertEqual(main(args + ["--budget", "ns/op=nan"]), 2)
            new.write_text("{}")
            self.assertEqual(main(args), 2)

    def test_budget_validation(self):
        for invalid in (["wrong=1"], ["ns/op=-1"], ["ns/op=inf"], ["ns/op=1", "ns/op=2"]):
            with self.assertRaises(ValueError):
                parse_budgets(invalid)

    def test_process_sample_count(self):
        data = artifact([1, 2, 3])
        data["metadata"]["comparison_key"]["process_samples"] = 5
        data["metrics"]["CLI/help ms/process"] = [1, 2, 3, 4, 5]
        self.assertEqual(len(compare_artifacts(data, data, {})), 2)
        data["metrics"]["CLI/help ms/process"].pop()
        with self.assertRaises(ValueError):
            compare_artifacts(data, data, {})


if __name__ == "__main__":
    unittest.main()
