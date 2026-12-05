# Workbench

My personal portfolio: a single-page site served by a small Go backend.

The site presents who I am, my current role, my MSc projects at Politecnico di
Torino, my research papers, my tech stack and my education. All of the content
lives in one JSON file, so updating the site means editing data, not markup.

## Highlights

- **One binary.** Templates, CSS, JS and content are embedded with `go:embed`,
  so the compiled executable is the whole site.
- **No frontend build step.** Plain HTML templates, CSS and vanilla JavaScript:
  no Node, no bundler, no framework.
- **Content as data.** `web/content/profile.json` drives every section. It is
  decoded strictly, so a typo in a field name stops the server at startup
  instead of silently hiding content.
- **Subtle motion.** Sections fade in on scroll and the background drifts
  slowly. Everything stays still when the OS asks for reduced motion.

## Tech stack

| Layer    | Tools                                                  |
| -------- | ------------------------------------------------------ |
| Backend  | Go 1.27, [chi](https://github.com/go-chi/chi) router   |
| Frontend | `html/template`, CSS, vanilla JS, JetBrains Mono       |
| Content  | `web/content/profile.json`                             |

## Getting started

Requires Go 1.27.4 or later.

```sh
git clone https://github.com/riccardobellanca/Workbench.git
cd Workbench
make run            # go run ./cmd/workbench
```

Then open http://localhost:8080.

| Command                  | What it does                              |
| ------------------------ | ----------------------------------------- |
| `make run`               | Run the server from source                |
| `make build`             | Build the binary into `bin/workbench`     |
| `PORT=9000 make run`     | Listen on a different port (default 8080) |

Files under `web/` are embedded at compile time, so restart the server after
changing them.

## Project structure

```
cmd/workbench/        entry point: router, middleware, port
internal/handler/     JSON API handlers (under /api)
web/
  content/profile.json  all the site content
  templates/index.html  the page, filled from profile.json
  static/css/site.css   styles (colours and fonts defined at the top)
  static/js/site.js     scroll reveals, active section, progress bar
  profile.go            Go types mirroring profile.json
  web.go                embedding, template rendering, static files
```

## Routes

| Route             | Description           |
| ----------------- | --------------------- |
| `GET /`           | The portfolio page    |
| `GET /static/*`   | Embedded CSS and JS   |
| `GET /api/hello`  | Sample JSON endpoint  |

## Editing the content

Open `web/content/profile.json` and change the relevant section. For example,
a new project is one more object in `projects`:

```json
{
  "title": "My Project",
  "year": "2026",
  "description": "What it does and how.",
  "tags": ["Go", "PostgreSQL"],
  "repo": "riccardobellanca/my-project"
}
```

Restart the server and the new card appears in the Projects section.

## Deployment

The build output is a single self-contained binary. Any host that can run it
works; the server reads the port from the `PORT` environment variable, which
most platforms set automatically.

```sh
make build
PORT=8080 ./bin/workbench
```

## Contact

- GitHub: [@riccardobellanca](https://github.com/riccardobellanca)
- LinkedIn: [riccardobellanca](https://www.linkedin.com/in/riccardobellanca/)
