#!/usr/bin/env python3
"""Check the public harness with toy data; never treat this as production evidence."""

import argparse
import datetime
import fcntl
import json
import os
from pathlib import Path
import sys
import uuid

sys.dont_write_bytecode = True
from run import digest, run, write_json


def fixture():
    rows = []
    days = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]
    for buyer, count in [(1, 1), (2, 5), (3, 13)]:
        for store in range(128):
            start = datetime.datetime(2021, 1, 1, 8 + store % 8)
            end = start + datetime.timedelta(hours=1)
            for ident in range(count):
                rows.append({
                    "modifier_uuid": str(uuid.UUID(int=buyer * 100 + ident)),
                    "customer_uuid": str(uuid.UUID(int=buyer)),
                    "store_uuid": str(uuid.UUID(int=1000 + buyer * 128 + store)),
                    "slot_day_of_week": days[store % 7],
                    "slot_type": ["planned", "express"][store % 2],
                    "activity": '("2026-11-17 12:00:00+00","2026-11-17 19:00:00+00")',
                    "slot_time": f'("{start:%Y-%m-%d %H:%M:%S}+00","{end:%Y-%m-%d %H:%M:%S}+00")',
                })
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--prepared", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    prepared, output = args.prepared.resolve(), args.output.resolve()
    output.mkdir()
    source = output / "synthetic-only.json"
    source.write_text(json.dumps(fixture()))
    metadata = {"kind": "synthetic harness validation only", "rows": 2432,
                "fixture_sha256": digest(source),
                "prepared": json.loads((prepared / "prepared.json").read_text()), "runs": []}
    env = dict(os.environ, GOMAXPROCS="1", GOGC="100", RULEIX_PRODUCTION_DUMP=str(source))
    with open("/private/tmp/ruleix-benchmark.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        for variant in ["baseline", "candidate"]:
            binary = prepared / (variant + ".test")
            if digest(binary) != metadata["prepared"][variant]["binary_sha256"]:
                raise RuntimeError("Prepared binary changed")
            local = dict(env, RULEIX_PUBLIC_DIGEST=str(output / (variant + "-digest.json")))
            metadata["runs"].append(run(
                [str(binary), "-test.run=^TestProduction", "-test.v"],
                output / (variant + "-oracle.txt"), local))
            metadata["runs"].append(run(
                [str(binary), "-test.run=^$",
                 "-test.bench=^BenchmarkProductionBatch$/^(Fresh|Repeated)$/^mixed$/^(1|100)$",
                 "-test.benchtime=1000x", "-test.cpu=1", "-test.benchmem"],
                output / (variant + "-benchmark.txt"), env))
        if (output / "baseline-digest.json").read_bytes() != (output / "candidate-digest.json").read_bytes():
            raise RuntimeError("Synthetic oracle/workload digests differ")
    write_json(output / "smoke-provenance.json", metadata)
    print("Synthetic public-harness checks passed on both revisions; no production timing claim.")


if __name__ == "__main__":
    main()
