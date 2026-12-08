# Ten-million-row production-proportion memory probe

Latest local results, 2026-12-08: three fresh processes per mode, 10,000,000
streamed rows, 150,006 IDs, Go 1.27.3 ARM64, GOMAXPROCS=1, GOGC=100,
GOMEMLIMIT=off. Retained index medians: cold 275.00 MB, clean rebuild
277.77 MB. Observed peak heap above fixture: 582.47 / 564.70 MB medians;
maximum whole-process RSS across all retained/active samples: 626.49 MB.
Read the [report](../../ten-million-index-memory.md) for units, limitations,
budget comparison and the distinction between heap, allocation traffic and RSS.

## Reproduce

The original private dump must exist at `.codex/data/production-dump.json`;
the runner verifies its SHA256. Use a fresh project-local output directory:

```sh
RULEIX_SCALE_OUTPUT="$PWD/.tmp/ten-million-memory-repeat" \
  python3 -B docs/experiments/ten-million-memory/run.py
```

The runner freezes root production source and common fixture files from
`1bf0f541`, compiles a private test binary, runs small-model checks and then
six fresh processes in cold/rebuild/cold/rebuild/cold/rebuild order. It waits
for competing builds/tests and uses the existing shared benchmark lock.
The 20-minute per-process timeout is a safety bound, not an iteration count.
Each target consumes exactly 10M rows once; rebuild also constructs one old
10M-row index in that process before measuring its replacement.

The test command is:

```sh
RULEIX_SCALE_MODE=cold RULEIX_SCALE_STAGE="$output/stage" \
  "$output/scale.test" -test.run='^TestScaleTenMillionMemory$' \
  -test.v -test.count=1 -test.timeout=20m
```

Use the runner to supply the dump/GC environment, serialize work, collect RSS
and select `clean-rebuild` for the other mode. Its output directory contains
the frozen source and binary; neither is checked in. The generated 10M rows
are never stored in an array or file.

## Evidence identity

- `scale_model_test.go.txt` and `scale_memory_test.go.txt` are byte-for-byte
  copies of the measured Go fixtures, retained as text attachments.
- `run-executed.py` is the exact executed wrapper, including historical
  machine-specific paths. It is an audit attachment, not the portable entry
  point. That run completed before temporary files were relocated under the
  project's subsequently updated `.tmp/` workflow rule.
- `run.py` changes only bootstrap/output path handling and adds result
  comments; it uses the exact measured Go fixtures. It is syntax-checked,
  rather than presented as a second independently measured series.
- `evidence/prepared.json` contains production, fixture and binary SHA256s.
  The executable hash belongs to the measured binary, not a future recompile.
- `evidence/results.json` retains every accepted raw memory and RSS sample;
  per-process `result.json` and `run.txt` preserve the individual observations.
  `summary.json` summarizes those observations without replacing them.
- `evidence/workflow.txt` and `initial-interruption.json` preserve the initial
  foreign-build guard abort. `workflow-resume.txt` contains the accepted series.
- The archive normalizes whitespace in text and compacts long JSON to meet
  the repository line limit. `evidence/archive.json` records original and
  archived hashes. Neither private input nor unrelated staged work is included.

Measured fixtures refer to this report instead of hard-coding results in the
frozen source. This adjacent record and the reproduction runner's comment
provide the latest comparable local numbers without changing fixture hashes.
