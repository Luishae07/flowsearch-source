# Artwork licences

The code of Flowsearch is under the AGPL-3.0. These pictures are **not**:

| File | What | Licence |
|---|---|---|
| `leo.svg` | Leo, the cartographer lion | CC BY-NC-ND 4.0 (Creative Commons Attribution-NonCommercial-NoDerivatives 4.0 International Public License), (c) Flowsearch |
| `oink.svg` | Oink, the privacy-sniffing pig | CC BY-NC-ND 4.0, (c) Flowsearch |
| the globe icon (`/favicon.svg`, made by `make_icon.py`) | the Earth with a dot on Berlin | CC0 1.0 (public domain). The country shapes are from Natural Earth, also public domain |

CC BY-NC-ND 4.0 means: you may share Leo and Oink with credit to Flowsearch, not for commercial use, and without changes. Full text: https://creativecommons.org/licenses/by-nc-nd/4.0/legalcode

If you run your own copy of Flowsearch under the AGPL, remove `leo.svg` and `oink.svg` (or replace them with your own) and the lines that use them (`leo.go`, `oink.go`, the `nv-leo` line in `nova.go`, `privHead()` in `trackrate.go`).
