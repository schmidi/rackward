# 0184 — A NAS's shared folders on its page

Status: accepted (asked for by the owner)
Date: 2026-12-29
Amends: 0046 (NAS storage)

## Context
Every NAS source reports its shared folders or datasets with their sizes, but they were only shown in Media →
*Library & storage*, which needs a media app, and without their free space.

## Decision
- **A card on the NAS's device page**: name, volume or pool, used, free. From the storage areas already read; no
  collector changes and nothing more is asked of a NAS.
- **A size a NAS doesn't give is a dash**, never a zero. A share on a volume with no room left shows 0 B free.
- **Health's volume rows** also say "of N" and "M free" when the source gives size and used.

## Consequences
- Folders on one volume or pool show the same free space; the card says so.
