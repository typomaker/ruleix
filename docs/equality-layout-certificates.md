# Stable equality handle layout certificates

An ordinary exact Upsert can change posting contents without changing dictionary
keys or their positions. Its read-only plan now certifies that every changed
entry existed, survives, retains its logical handle, and resolves to its original
physical offset. The owner must have matching precision and exactly one live
handle per dictionary set. A valid attached inverse cache and policy-free
preparation are required. If a later leaf invalidates that cache, all certificates
are discarded. Certificates are temporary writer-call metadata.

Handle preflight skips certified equality/Not components; their directory needs
no retirement, reservation, movement or free-list compaction. Insertions,
erasures, missing inverse columns, precision fitting and inconsistent touched
handles retain complete preflight. Search still observes an entire batch under
the common RWMutex. This does not move mutation outside that lock or introduce
resource locks. It removes one global dependency for layout-preserving updates;
insert/delete handle deltas and global compiler dependencies remain unfinished.

Focused tests and complete functional tests pass (13.787s, root statement
coverage 94.2%); lint reports zero issues. Full race passes (175.526s). Combined changed executable-line coverage is
172/177 (97.18%); diff checks and the 500-line limit pass.
No performance claim is made for this later source revision. Equality bitmap-directory measurements use
previous frozen binaries and must not be attributed to certificates.
