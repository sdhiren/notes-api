# notes-api

A tiny JSON API for text notes, written in Go using only the standard library.
Notes are kept in memory, so they are lost when the server stops.

## Run

```bash
go run .        # listens on :8080 (set PORT to change it)
go test ./...
```

## API

| Method | Path | Success | Errors |
|---|---|---|---|
| GET | `/notes` | 200 + list of notes | |
| POST | `/notes` with body `{"text": "..."}` | 201 + the new note | 400 if `text` is missing |
| GET | `/notes/{id}` | 200 + the note | 400 if `id` isn't a number, 404 if the note doesn't exist |
| DELETE | `/notes/{id}` | 204 (no body) | 400 if `id` isn't a number, 404 if the note doesn't exist |

## Example

```bash
curl -s -X POST localhost:8080/notes -d '{"text":"buy milk"}'
curl -s localhost:8080/notes
curl -i -X DELETE localhost:8080/notes/1
```
