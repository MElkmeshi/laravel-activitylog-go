---
title: Cleaning up the log
weight: 2
---

After using the package for a while, you might have recorded a lot of activity. This package provides the `activitylog:clean` command to clean the log.

Running this command deletes activity older than `Config.CleanAfterDays`, which defaults to 365:

```sh
go run . activitylog:clean
```

Use `--force` in production. Without it the command refuses to delete records. Schedule this command with your application's scheduler or deployment platform.

## Define the log to clean

```sh
go run . activitylog:clean my_log_channel
```

## Overwrite the days to keep per call

```sh
go run . activitylog:clean --days=7
go run . activitylog:clean --days=7 --force my_log_channel
```

Retention must be a positive integer no greater than 3650000. A record exactly at the cutoff survives. The cutoff uses calendar days and the framework clock. You can also call `From(ctx).Clean(ctx, 7, nil)`, or pass a log-name pointer instead of nil.

The configured store and cleanup action apply to both the command and the Go API.

## MySQL: rebuild index and reclaim space after clean

MySQL administrators may choose to run `OPTIMIZE TABLE activity_log` or `ANALYZE TABLE activity_log` in maintenance mode. These operations can lock reads and writes. The package never runs them automatically.
