# Gator CLI
A very simple blog aggregator to read RSS feeds.  Atom and RSS 1.0 formats are somewhat supported by still need
additional work.

## Dependencies
Golang and Postgres must be installed.

## Quick Start
```bash
$ go install "https://github.com/nazwadi/gator"
$ go build .
$ ./gator reset
$ ./gator register username
$ ./gator login username
$ ./gator addfeed "Go Dev Blog" "https://go.dev/blog/feed.atom"
$ ./gator addfeed "Boot.dev Blog" "https://blog.boot.dev/index.xml"
$ ./gator agg 10s
CTRL+C
$ ./gator browse 5
```