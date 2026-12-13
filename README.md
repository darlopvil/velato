# velato

A lightweight, private, JavaScript-free frontend for [tezenis.com](https://www.tezenis.com). Your browser only talks to velato; velato fetches what you ask for from Tezenis at that moment and shows it as plain HTML, without trackers or ads.

> Work in progress: search, categories and product pages are being built issue by issue.

## Features

- Your browser only connects to velato.
- No JavaScript, no cookies, no trackers and no ads.
- Light: no web fonts and no images of its own.
- The same URLs as tezenis.com, so a redirect rule only needs to change the host.

## Legal notice

velato is an independent, non-commercial, personal project. It is **not affiliated with, endorsed by or sponsored by Tezenis or Calzedonia S.p.A.** "Tezenis" is a trademark of its owner, used here only to describe what this software works with. No logos are used.

**velato is not a shop, reseller or intermediary.** It sells nothing, has no cart, takes no orders or payments and has no user accounts. To buy, every product links to its official page on tezenis.com.

**What velato does:** when someone searches or opens a product, it requests, at that moment, the same publicly available data that tezenis.com loads for an anonymous visitor in an ordinary browser, and renders it as plain HTML without trackers, ads or JavaScript. Only the presentation changes.

**What velato does not do:**

- **It stores nothing.** No database and nothing written to disk. Data is only kept in memory, and only for as long as tezenis.com itself lets a browser keep it; it is lost on restart.
- It does not log searches or the products people open.
- It does not keep or forward cookies, and it never sends Tezenis's analytics or recommendation tracking.
- It is not a crawler: it does not crawl, mirror or redistribute the catalogue, and only fetches what a person asks for.
- It never gets around logins, CAPTCHAs or any other access control. If one ever stood in the way, velato would stop rather than circumvent it.

Product names, photos and prices belong to their owners and are shown as they come. The official website always prevails.

velato is licensed under the AGPL-3.0 and provided "as is", without warranty of any kind (see [LICENSE](LICENSE)). Anyone running an instance is responsible for complying with the law and with the terms of the services involved, including what their own web server logs.

If you represent Tezenis and have a concern about this project, please open an issue and it will be looked at in good faith.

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