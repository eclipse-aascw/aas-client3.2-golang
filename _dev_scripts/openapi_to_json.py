# SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
#
# SPDX-License-Identifier: MIT

"""
Convert the vendored OpenAPI documents from YAML to JSON.

The client may depend only on the standard library and aas-core3.2-golang,
also in its tests, so the conformance check (internal/conformance) and the
generator of the profiles read the JSON copies, which this script writes next
to the YAML files in testdata/openapi (for example,
Entire-API-Collection-V3.2.json next to Entire-API-Collection-V3.2.yaml).

Run it whenever the YAML files change, and commit the JSON files with them:

    python3 -m venv venv
    venv/bin/pip install -r _dev_scripts/requirements.txt
    venv/bin/python _dev_scripts/openapi_to_json.py

With --check, it only tells whether the JSON files are up to date.
"""

import argparse
import json
import pathlib
import sys

import yaml

REPO_ROOT = pathlib.Path(__file__).resolve().parent.parent
OPENAPI_DIR = REPO_ROOT / "testdata" / "openapi"


def convert(path: pathlib.Path) -> str:
    """Give the JSON text of the YAML document at path."""
    with path.open(encoding="utf-8") as fid:
        document = yaml.safe_load(fid)

    # The keys stay in the order of the YAML, so that the operations keep
    # the order of the specification. default=str covers the dates, which
    # YAML parses but JSON does not know.
    return (
        json.dumps(document, indent=2, ensure_ascii=False, default=str) + "\n"
    )


def main() -> int:
    """Execute the main routine."""
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--check",
        action="store_true",
        help="Only check that the JSON files are up to date, without writing them",
    )
    args = parser.parse_args()

    outdated = []
    for path in sorted(OPENAPI_DIR.rglob("*.yaml")):
        target = path.with_suffix(".json")
        text = convert(path)
        if target.exists() and target.read_text(encoding="utf-8") == text:
            continue

        outdated.append(target)
        if not args.check:
            target.write_text(text, encoding="utf-8")

    for target in outdated:
        verb = "is out of date" if args.check else "written"
        print(f"{target.relative_to(REPO_ROOT)} {verb}")

    return 1 if args.check and outdated else 0


if __name__ == "__main__":
    sys.exit(main())
