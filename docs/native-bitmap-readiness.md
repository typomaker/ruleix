# Native bitmap readiness certificates

This document records its intermediate checkpoint. The current
[atomic publication candidate](atomic-search-publication.md) supersedes its
Search-lock/pending-integration status; measured checkpoint results retain their
original attribution.


This intermediate step follows private payload sealing (a57fbd2) and the approved
[immutable publication plan](immutable-publication-plan.md). It distinguishes a
prepared immutable payload from a known content hash or an enabled COW root flag.
Public Search still holds RWMutex; complete immutable Search views and atomic
publication are not yet integrated.

## Payload and owner certificates

Interned canonical records now carry readiness for their actual bitmap pointer.
A new canonical is prepared before any component binds it. A known-ready input
needs no source ownership write; cloneNew snapshots already return prepared
private headers. Reusing a ready canonical skips preparation. Seeded unready
records are private/unpublished, are prepared once, and update the matching
canonical or collision record without changing its source ID. Synthetic hash
collisions never transfer readiness between different payloads.

Equality and ordered native indexes retain one owner-level readiness flag rather
than an extra flag on every posting. Wildcard owners and derived MatchAll nodes
also retain their own certificates. Native interning propagates readiness to the
owner, and Search preparation skips ownership marking when that certificate is
valid. Dictionary packing/relocation/rollback distinguish already-ready records
from new private inputs. Cold extension helpers detach and seal changed payloads
when extending an already-ready equality index. Capturing a paged equality read
view first prepares previously private cold payloads.

Prepared equality afterimages, wildcard replacements, ordered pruning/additions,
fitting merges, compacted IDs and hydrated singletons preserve the certificate
through the private-payload sealing discipline. Rebuilt native constructors carry
wildcard readiness when sharing an old wildcard. Cold wildcard insertion clears
its certificate; equality insertion also invalidates its old source/class.
Unknown hashes in the writer cache remain insufficient proof of preparation.

Flags are grouped with existing native-header fields; canonical readiness uses
the record's existing alignment space on the 64-bit target. No per-posting
readiness array or permanent second bitmap dictionary is introduced. Actual
header/page/canonical capacity and retained/peak census remain performance gates;
this statement does not substitute for those measurements.

## Ordered header and buffer lifetime

Packing Between singleton postings now detaches changed block/item headers and
rekeys the packed arena to the new first item. Restoration creates prepared
singleton payloads and private headers, preserving both the original bitmap view
and the intermediate packed view. Trimming small-bound item capacity also detaches
the owning block header.

An ordered read-view helper marks its shared header array. Private mutations,
compaction and rebuilt arrays clear that sharing marker. Streaming fitting must
not clear/recycle a shared previous array: readers can retain it after the writer
moves on. Unpublished private arrays retain the existing recycling path. The
public immutable publisher still needs to call this read-view helper.

## Verification

The new race control repeatedly interns/prepares native equality and ordered
owners while another goroutine ORs the previously published payloads into private
scratch, exercising real container ownership-marker reads. Tests also retain two
ordered versions across successive fits, pin original/packed/restored Between
headers, verify canonical/collision IDs and readiness independently, and check
cold equality/CompareBy extension behavior. Per-container marker checks supplement
the COW root flag. An initial hand-built bounds fixture omitted its empty wildcard;
that fixture was corrected before the final successful suites.

Full tests pass (14.159s, root statement coverage 94.7%), full race passes
(172.953s), and additional cold-extension race checks pass (2.291s). Compatible
Go 1.26/v2.12.2 lint reports zero issues. Merged full/cold changed executable-line
coverage is 165/167 (98.80%); diff and 500-line checks pass. The earlier stale
full race job was stopped after the fixture error was identified, and is not
reported as a pass. These are verification results, not timed performance claims.

Immutable compiled graph capture must still rebind every execution, exclusion,
query-key and Inspector edge away from mutable native leaves. Search must then
capture one atomic version for the complete batch and share scratch pools and
telemetry across versions without retaining retired read graphs. Production-
shaped latency, allocation, retained/peak memory and reclamation gates remain open.
