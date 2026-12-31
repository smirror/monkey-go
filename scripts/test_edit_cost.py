import json
import unittest
from itertools import product

from edit_cost import MODES, RESULTS, STATES, report


def sample_targets(rejected, mode):
    targets = dict(setup=1, load=5, parse=5, check=5)
    if rejected:
        return targets
    targets.update(compile=5, startup=1)
    if mode != "off":
        targets["track"] = 1
    return targets


def sample_impact(edit, state):
    cold = state == "before" or edit == "public"
    check = run = []
    if cold:
        check = run = ["a", "b"]
    elif edit in ("leaf", "shared"):
        check, run = ["a"], ["a", "b"]
    return dict(Status="cold" if cold else "compared", Units=2, Check=check,
                MaySkipCheck=sorted({"a", "b"}.difference(check)), Run=run, Reasons=dict.fromkeys(run, "changed"))


def sample(i, edit, state, mode):
    change = edit if state == "edited" else "none"
    rejected = change == "public"
    targets = sample_targets(rejected, mode)
    row = dict(Iteration=i, Edit=edit, State=state, Mode=mode, Result=RESULTS[change],
               Targets=targets, NS=dict.fromkeys(targets, 100 if rejected else i),
               Bytes=dict.fromkeys(targets, 0), ElapsedNS=100 * (STATES.index(state) + 1) + i,
               Extra=i)
    # Median of sums differs from sum of phase medians.
    row["Bytes"]["setup"] = (10, 0, 0)[i]
    row["Bytes"]["load"] = (0, 20, 0)[i]
    if mode == "off":
        return row
    if rejected:
        row["Impact"] = dict(Status="rejected", Units=0, Check=None, MaySkipCheck=None, Run=None, Reasons=None)
        return row
    row["Bytes"]["track"] = 4 if mode == "module" else 8
    row["Impact"] = sample_impact(edit, state)
    return row


def summarize(rows):
    return report("EDIT " + json.dumps(row) for row in rows)


class EditCostTests(unittest.TestCase):
    def setUp(self):
        self.rows = [sample(*key) for key in product(range(3), RESULTS, STATES, MODES)]

    def test_summary(self):
        text = summarize(self.rows)
        self.assertEqual(text, summarize(reversed(self.rows)))
        self.assertIn("| leaf | module | 101 | 201 | 202 | 301 | 14 | 1/2 | 2/2 |", text)
        self.assertIn("| 0/2 | 0/2 |", text)
        self.assertIn("| rejected | rejected |", text)
        self.assertIn("| off | check | 12 | 1.0 | 0.0 | 5 |", text)
        self.assertIn("| off (rejected) | check | 3 | 100 | 0 | 5 |", text)
        self.assertIn("| definition | track | 12 | 1.0 | 8.0 | 1 |", text)
        self.assertIn("| module | track | 12 | 1.0 | 4.0 | 1 |", text)
        self.assertIn("2 iterations", summarize(self.rows[:90]))

    def test_phase_coverage_by_mode(self):
        for row in self.rows:
            row["NS"]["load"] = MODES.index(row["Mode"]) + 1
        lines = summarize(self.rows).splitlines()
        for number, mode in enumerate(MODES, 1):
            self.assertIn(f"| {mode} | load | 12 | {number}.0 | 0.0 | 5 |", lines)
            self.assertIn(f"| {mode} (rejected) | load | 3 | {number} | 0 | 5 |", lines)
            self.assertIn(f"| {mode} | compile | 12 | 1.0 | 0.0 | 5 |", lines)
            self.assertIn(f"| {mode} | startup | 12 | 1.0 | 0.0 | 1 |", lines)
            rejected = [line.split("|")[2].strip() for line in lines if line.startswith(f"| {mode} (rejected) |")]
            self.assertEqual(rejected, ["setup", "load", "parse", "check"])

    def test_incomplete(self):
        for rows in ([], self.rows[:45], self.rows[:-1], self.rows + self.rows[:1],
                     self.rows[45:], [r for r in self.rows if r["Edit"] != "leaf"]):
            with self.subTest(count=len(rows)), self.assertRaises(ValueError):
                summarize(rows)
        with self.assertRaisesRegex(ValueError, "line 2"):
            report(["=== RUN", "EDIT {"])

    def test_invalid_sample(self):
        for changes in (dict(Result="i64:42"), dict(ElapsedNS=-1), dict(Iteration=True),
                        dict(Mode="other"), dict(Bytes={}), dict(NS=None), dict(Targets={})):
            with self.subTest(changes=changes), self.assertRaises(ValueError):
                summarize([dict(self.rows[0], **changes)] + self.rows[1:])

    def test_rejection(self):
        row = sample(0, "public", "edited", "module")
        others = [r for r in self.rows if r != row]
        for field, phase in product(("Targets", "NS", "Bytes"), ("compile", "startup", "track")):
            with self.subTest(field=field, phase=phase), self.assertRaises(ValueError):
                summarize([dict(row, **{field: dict(row[field], **{phase: 0})})] + others)
        for change in (dict(Status="compared"), dict(Units=2), dict(Check=["a"]), dict(Run=["a"])):
            with self.subTest(change=change), self.assertRaisesRegex(ValueError, "invalid impact"):
                summarize([dict(row, Impact=dict(row["Impact"], **change))] + others)

    def test_overlap(self):
        row = sample(0, "leaf", "edited", "module")
        row["Impact"]["MaySkipCheck"] = ["a"]
        with self.assertRaisesRegex(ValueError, "invalid impact partition"):
            summarize([row])

    def test_inconsistent_impact(self):
        self.rows[1]["Impact"]["Reasons"]["a"] = "different"
        with self.assertRaisesRegex(ValueError, "inconsistent impact"):
            summarize(self.rows)

    def test_restored_result(self):
        self.rows[-1]["Result"] = RESULTS["public"]
        with self.assertRaisesRegex(ValueError, "expected Result"):
            summarize(self.rows)


if __name__ == "__main__":
    unittest.main()
