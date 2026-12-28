"""Replay the same closed collection propositions on two engines and Z3.

Run from the checkout under test. Use --observe for a baseline inventory:
unsupported queries are recorded, never reported as proofs. In normal mode a
missing proof or counterexample is a failure. No tool is installed by this script.
"""
import argparse
import json
from pathlib import Path
import re
import subprocess
import tempfile


CASES = Path(__file__).with_name('collection_claims.tsv')


def claims(prefix):
    for row in CASES.read_text(encoding='utf8').splitlines():
        if row.startswith('#') or not row:
            continue
        name, body = row.split('\t')
        if name.startswith(prefix):
            yield name, body


def check_registry():
    registry = Path('src/methods/methods.go').read_text(encoding='utf8')
    table = registry.split('var operations = map[string]string{', 1)[1].split('}', 1)[0]
    names = set(re.findall(r'"(\w+)":', table))
    used = {name for _, body in claims('') for name in re.findall(r'\.(\w+)\(', body)}
    if not names or names - used:
        raise ValueError(f'check intrinsic inventory: {sorted(names - used)}')


def execute(app, source, *flags):
    return subprocess.run([app, *flags, source], capture_output=True,
                          text=True, timeout=30, cwd=source.parent,
                          input='a\nbb\n' if flags[0] == 'run' else '')


def replay(app, source, expected):
    for engine in ['--types', '--engine=vm']:
        run = execute(app, source, 'run', engine)
        if run.returncode or run.stdout.strip() != expected:
            raise RuntimeError(f'{engine}: {run.stdout}{run.stderr}')


def check(app, source, claim, negative):
    op = '!' if negative else ''
    program = f'fn claim() -> Bool {{ {claim} }}; fn f() {{ {op}claim() }}'
    source.write_text(program + '; print(f())', encoding='utf8')
    replay(app, source, 'false' if negative else 'true')
    source.write_text(program, encoding='utf8')
    run = execute(app, source, 'verify', '--function', 'f', '--prove')
    expected = 'f: failed' if negative else 'f: verified'
    if run.returncode == int(negative) and run.stdout.splitlines()[:1] == [expected]:
        return expected[3:]
    message = (run.stdout + run.stderr).strip().replace(str(source), 'case.mk')
    if run.returncode == 1 and 'unsupported verification type Stream<' in message:
        return 'unsupported Stream'
    return f'non-proof ({run.returncode}): {message}'


def inventory(app, source, prefix):
    for name, body in claims(prefix):
        try:
            results = [check(app, source, body, negate) for negate in [False, True]]
        except (RuntimeError, subprocess.TimeoutExpired) as error:
            results = [f'replay error: {error}']
        expected = (['unsupported Stream'] * 2 if name.startswith('Stream.')
                    else ['verified', 'failed'])
        yield {'operation': name, 'results': results, 'expected': expected,
               'passed': results == expected}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--observe', action='store_true')
    parser.add_argument('--prefix', default='')
    args = parser.parse_args()
    check_registry()
    with tempfile.TemporaryDirectory(prefix='monkey-collection-check-') as tmp:
        app = Path(tmp) / 'monkey'
        subprocess.run(['go', 'build', '-o', app, '.'], check=True, timeout=180)
        rows = list(inventory(app, Path(tmp) / 'case.mk', args.prefix))
    if not rows or len(rows) != len({row['operation'] for row in rows}):
        raise ValueError('no cases or duplicate operation')
    print(json.dumps(rows, ensure_ascii=False, indent=2))
    if not args.observe and not all(row['passed'] for row in rows):
        raise SystemExit(1)


if __name__ == '__main__':
    main()
