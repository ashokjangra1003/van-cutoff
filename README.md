# Van Cutoff

Find the latest loading time for a delivery van with a fixed stop order and customer deadlines.

**Go 1.22+** · Standard library · Backward scheduling

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a tight intermediate stop. To try your own data, send one JSON object to standard input.

```json
{"stops":[[10,5,60],[20,5,120]]}
```

The result is written to standard output.

```json
45
```

## How it works

Each stop is a triple of travel minutes from the previous point, unloading minutes, and the latest completion minute. Scan backwards to account for tight early deadlines. All times refer to one service day. Waiting and traffic variation are excluded.

Read [the implementation](latest_start.go) and [the test cases](latest_start_test.go) together. The tests also cover a departure at midnight and an impossible deadline. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Add opening times and calculate where the van has to wait.
