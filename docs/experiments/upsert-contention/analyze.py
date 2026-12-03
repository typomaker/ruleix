"""Summarize actual RWMutex blocking events and focused writer CPU profiles."""
import argparse
import json
from pathlib import Path
import re


def block_stats(path):
    samples = []
    locations = {}
    in_locations = False
    current = None
    for line in path.read_text().splitlines():
        if line == "Locations":
            in_locations = True
            continue
        if line == "Mappings":
            in_locations = False
        if not in_locations:
            match = re.match(r"\s*(-?\d+)\s+(-?\d+)\s*:\s*([\d ]+)\s*$", line)
            if match:
                samples.append((int(match[1]), int(match[2]), set(map(int, match[3].split()))))
        else:
            match = re.match(r"\s*(\d+):", line)
            if match:
                current = int(match[1])
                locations[current] = line
            elif current is not None:
                locations[current] += " " + line
    result = {}
    for kind, symbol in (("reader", "sync.(*RWMutex).RLock"),
                         ("writer", "sync.(*RWMutex).Lock")):
        identifiers = {key for key, text in locations.items() if symbol in text}
        count = delay = 0
        for events, nanoseconds, stack in samples:
            if stack & identifiers:
                count += events
                delay += nanoseconds
        result[kind] = {"blocked_events": count, "total_wait_ms": delay / 1e6,
                        "mean_blocked_wait_us": delay / count / 1000 if count else None}
    return result


def seconds(value):
    if value == "0":
        return 0
    match = re.fullmatch(r"([\d.]+)(ns|us|µs|ms|s)", value)
    factors = {"ns": 1e-9, "us": 1e-6, "µs": 1e-6, "ms": 1e-3, "s": 1}
    if not match:
        raise ValueError(f"Unexpected pprof duration: {value}")
    return float(match[1]) * factors[match[2]]


def cpu_stats(path):
    values = {}
    for line in path.read_text().splitlines():
        match = re.match(r"\s*(\S+)\s+[\d.]+%\s+[\d.]+%\s+(\S+)\s+[\d.]+%\s+(.+)", line)
        if not match:
            continue
        name = match[3]
        if name.endswith(".Upsert"):
            values["upsert_s"] = seconds(match[2])
        if name.endswith(".prepareMutableSearch"):
            values["prepare_search_s"] = seconds(match[2])
        if name.endswith(".Checksum"):
            values["checksum_s"] = seconds(match[2])
        if name.endswith(".planUpsert"):
            values["read_plan_s"] = seconds(match[2])
        if ".(*indexMutation[" in name and name.endswith(".visit"):
            values["mutation_s"] = seconds(match[2])
    total = values.get("upsert_s", 0)
    for name in ("prepare_search", "checksum", "read_plan", "mutation"):
        values[name + "_pct_writer"] = 100 * values.get(name + "_s", 0) / total if total else None
    return values


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    result = {}
    for directory in sorted((args.output / "profiles").iterdir()):
        if not directory.is_dir():
            continue
        result[directory.name] = {"blocking": block_stats(directory / "block-raw.txt"),
                                  "writer_cpu": cpu_stats(directory / "cpu-top.txt")}
    (args.output / "profiles-summary.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
