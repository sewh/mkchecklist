mkchecklist
===========

A simple CLI tool for rendering a mustache files and posting them to a [Memos](https://usememos.com) instance. Primary use case is rendering checklists for others to use.

## Building

```bash
go build
./mkchecklist
```

## Usage

When run on its own, `mkchecklist` will render the mustache file and print it to screen.

```
/mkchecklist -f examples/main.mustache

Hello, world!

This is a part

List:

- [ ] Do a cool thing
- [ ] Do another cool thing
```

When run with the `--publish` flag, the rendered output will be posted to a Memos instance instead of being written out to the terminal. For this to work, the `--url` (`env: MKCHECKLIST_URL`) and `--auth-token` (`env: MKCHECKLIST_AUTHTOKEN`) flags must be set to the Memos URL and the MEMOS API Authorization token respectively.

```
./mkchecklist -f examples/main.mustache -u "http://localhost:5230/" -t "memos_pat_1234567890" -p
Published!

# or...

MKCHECKLIST_URL='http://localhost:5230/' MKCHECKLIST_AUTHTOKEN='memos_pat_1234567890' ./mkchecklist -f examples/main.mustache -p
Published!
```
