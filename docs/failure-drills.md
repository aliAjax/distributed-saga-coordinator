# Failure drills

- Kill after participant acceptance; restart and verify higher fencing token plus idempotent duplicate receipt.
- Delay participant past timeout; bounded retry must enter compensation/manual review.
- Corrupt timeline hash and verify audit detects the first broken predecessor.
- Publish v2 while v1 runs; execution remains pinned to its definition version.
