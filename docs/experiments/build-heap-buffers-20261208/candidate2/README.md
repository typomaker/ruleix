# Candidate2: bounded Build buffer reuse

See [scope, measurements, ownership and limitations](../../../build-heap-experiments.md).
Parent d50a1060298358ac22989e62775c6b5e8f6cb260; patched production hashes and
fixture/binary identities are in pair/prepared.json. source/ preserves the exact
admitted patch and new unit tests. Common fixture attachments and setup.py are
in the parent evidence directory. Driver paths identify original private scratch.

Run driver.py prepare, latency, memory, profile and search in that order, using
the original private dump with the recorded SHA256, fresh output and the shared
exclusive benchmark lock. See the parent README for fixture restoration.
resume.py documents the excluded foreign-Go interruption and fixed-plan replay;
interrupted-* groups are evidence excluded from admission summaries. confirm.py
runs the predetermined selected-case comparison and Build confirmation;
tail-check.py collects matched profiles and exactly one24-process focused tail
check. checks.py records full tests/vet/v2 lint/race/changed coverage. No source
changes occurred between the initial, confirmation and focused tail binaries.

Admission uses normal-rate timings and MemStats, separately from diagnostic
profiles. No Search speedup or exact microarchitectural explanation is claimed.
The RSS postprocessor in the parent directory excludes terminal zeros without
modifying raw samples; it is a supplemental whole-process metric only.
archive.json records normalization, hashes, split text and compressed coverage.
The production dump and executable binaries are excluded.
