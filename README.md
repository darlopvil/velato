# velato

A lightweight, private, JavaScript-free frontend for [tezenis.com](https://www.tezenis.com). Your browser only talks to velato; velato fetches what you ask for from Tezenis and shows it as plain HTML, without trackers or ads.

**velato is not affiliated with Tezenis or Calzedonia.** The full legal notice is coming in #2.

> Work in progress: search, categories and product pages are being built issue by issue.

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
