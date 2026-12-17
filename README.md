# <img src="static/favicon.svg" alt="" width="32" height="32"> velato

A lightweight, private, JavaScript-free frontend for [tezenis.com](https://www.tezenis.com). Your browser only talks to velato; velato fetches what you ask for from Tezenis at that moment and shows it as plain HTML, without trackers or ads.

## Features

- A shop window: every department and category on the home page, with subcategories that open in place without JavaScript, read from Tezenis's own menu at the moment you open it.
- Category pages as a shop window: photos, prices, offers and colours, 24 products a page as on Tezenis, sortable, with the category's subcategories beside them. One request to Tezenis per page.
- Tezenis's filters (size, colour with its samples, type, collection…), without JavaScript; a size chosen once stays on while moving between kinds of product.
- Search with the same cards, filters, sorting and pagination as a category, the search kept in the box.
- Product pages: photos, price, offer, colours with their swatches, sizes with their availability, description and composition, from Tezenis's own product data (about 6 KB of JSON, never its full product page), and a link to buy on the official page.
- Tezenis's guides, one click away in the header: the size guide with its bra size calculator (a form, no JavaScript) and the videos of how to measure, the guides of bras and of tights, and the style guide.
- Your browser only connects to velato, photos and videos included: they go through velato under the same path as on Tezenis's image service and on Calzedonia's video server.
- Accessible: checked with axe (WCAG 2.2 AA) on every kind of page, usable by keyboard and at 400% zoom.
- No JavaScript, no cookies, no trackers and no ads.
- Light: no web fonts.
- The same URLs as tezenis.com, so a redirect rule only needs to change the host.

## Legal notice

velato is an independent, non-commercial, personal project. It is **not affiliated with, endorsed by or sponsored by Tezenis or Calzedonia S.p.A.** "Tezenis" is a trademark of its owner, used here only to describe what this software works with. No logos are used.

**velato is not a shop, reseller or intermediary.** It sells nothing, has no cart, takes no orders or payments and has no user accounts. To buy, every product links to its official page on tezenis.com.

**What velato does:** when someone opens a page, searches or opens a product, it requests, at that moment, the same publicly available data that tezenis.com loads for an anonymous visitor in an ordinary browser, and renders it as plain HTML without trackers, ads or JavaScript. Only the presentation changes. It talks to two hosts only: www.tezenis.com, and images.calzedonia.com for the size guide's videos.

**What velato does not do:**

- **It stores nothing.** No database and nothing written to disk. Data is only kept in memory, and only for as long as tezenis.com itself lets a browser keep it; it is lost on restart.
- It does not log searches or the products people open.
- It does not keep or forward cookies, and it never sends Tezenis's analytics or recommendation tracking.
- It is not a crawler: it does not crawl, mirror or redistribute the catalogue, and only fetches what a person asks for.
- It never gets around logins, CAPTCHAs or any other access control. If one ever stood in the way, velato would stop rather than circumvent it.

Product names, photos and prices belong to their owners and are shown as they come. The official website always prevails.

velato is licensed under the AGPL-3.0 and provided "as is", without warranty of any kind (see [LICENSE](LICENSE)). Anyone running an instance is responsible for complying with the law and with the terms of the services involved, including what their own web server logs.

If you represent Tezenis and have a concern about this project, please open an issue and it will be looked at in good faith.

## Caching

velato keeps **no data cache**. Every response from Tezenis is dropped once the page built from it has been sent; the only sharing is between identical requests that are in flight at the same moment. What your browser may keep is exactly what tezenis.com allows a browser to keep, and no longer.

| Resource (measured Dec 2026) | Tezenis sends | velato sends |
|---|---|---|
| Home, category and search pages | `no-cache, no-store, must-revalidate` | `no-store` |
| Product data (`Product-Variation`) | `no-cache, no-store, must-revalidate` | `no-store` |
| Size and style guides | `no-cache, no-store, must-revalidate` | `no-store` |
| Product images, filter colour samples, guides' pictures | `public, max-age=2592000` (30 days) | `private`, with the time left (30 days minus the image's `Age`) |
| The size guide's videos (images.calzedonia.com) | nothing | `no-store` |

The site registers no service worker. Pages built from more than one response take the strictest of their values. The size guide's calculator answers with `no-store`: measurements are never kept anywhere.

## Limits

To keep each visitor's use reasonable, velato counts, per IP (IPv6 by /64), the requests that really go to Tezenis: 30 pages at once, refilled at 30 a minute, and images apart, 96 at once (four listings of 24), refilled at 48 a minute; each piece a video player asks for counts as an image. Past a limit, velato answers 429 with the time to wait. The IP is only used for this and is never logged.

## Health checks

- `/health` asks Tezenis nothing: it reports what real traffic found. It answers `ok`, or 503 with one `reason:` line per problem: the guard paused after Tezenis pushed back, Tezenis unreachable, a menu, listing or product that could not be read, photos failing. Each area turns green again with its next success.
- `/health/full` does what a person does, home page, the menu's first category, its first product and that product's first photo, and answers `ok` with each step's time, or 503 with the step that broke. Its result is kept for 30 minutes whatever the polling interval: 4 requests (about 3.1 MB decoded) per check, 192 requests a day at most.

## Running it

```bash
cp docker-compose.yml.example docker-compose.yml   # adapt the network name
docker compose up -d --build
```

| Variable | Default | Meaning |
|---|---|---|
| `VELATO_HOST` | `0.0.0.0` | Listen address |
| `VELATO_PORT` | `8080` | Listen port |

`velato -probe '/es/search/?q=pijama'` requests one path from tezenis.com and prints its status, size, time and caching headers, then exits. Inside the container: `docker exec velato_app /velato -probe '/es/'`.

## Licence

AGPL-3.0: anyone who runs a modified copy as a web service must share its source. See [LICENSE](LICENSE).
