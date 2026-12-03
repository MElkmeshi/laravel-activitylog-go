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

The `--days` option overrides the configured retention for this run. It must be a positive number of days.

## MySQL: rebuild index and reclaim space after clean

MySQL administrators may choose to run `OPTIMIZE TABLE activity_log` or `ANALYZE TABLE activity_log` in maintenance mode. These operations can lock reads and writes. The package never runs them automatically.
