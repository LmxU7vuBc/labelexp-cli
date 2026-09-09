# labelexp-cli

`labelexp` converts labeled JSONL into a compact review CSV. It is aimed at small annotation reviews where the source of truth stays line-oriented but reviewers need a spreadsheet-friendly view.

## What it does
- Reads one JSON object per line with `id`, `text`, and `label`.
- Writes `id,label,text,notes` in input order.
- Lets `encoding/csv` handle commas, quotes, and embedded newlines.
- Accepts a local file or an HTTP(S) source through `--url`.
- Reports malformed lines on stderr and continues with valid records.

## Input contract
Expected object:
```json
{"id":"a1","text":"The model refused the request.","label":"refusal","notes":"reviewer 2"}
```
`id`, `text`, and `label` are required. `notes` is optional. Unknown fields are ignored, which keeps the exporter tolerant of evolving annotation schemas.

## Usage
```sh
go run . data.jsonl --out review.csv
go run . --url "$LABEL_SOURCE" --out review.csv
```
A local checkout can be prepared with:
```sh
git clone https://github.com/LmxU7vuBc/labelexp-cli
cd labelexp-cli
```

## Edge cases
- Blank lines are ignored.
- A record with an empty required field is skipped and counted.
- HTTP sources must return 200 within the timeout (default 15s).
- The output file is created even when all records are rejected, so downstream steps can inspect an empty CSV.

## Tests
```sh
go test ./...
```

## Notes
The exporter is not a full JSON Schema validator; it enforces only the fields needed by the review workflow.
