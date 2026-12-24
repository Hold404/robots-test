# RobotsCI test robot

A battery simulator for testing GitHub Actions and RobotsCI hosted builds.
No hardware, external Go modules, credentials or robot access required.

```sh
go test ./...
go run . 18
# {"battery_percent":18,"action":"recharge"}
```

Connect this repository's `main` branch in RobotsCI and check the root
`robotsci.yaml`. Complete onboarding, then push a new commit to `main`.
For a repeatable smoke test change `DEMO_BATTERY` from `"18"` to `"19"`.
Both values request a recharge. A value of `"21"` deliberately fails the
hosted test while the Go unit tests still pass. Revert to restore green.

On success expect the Linux binary, JSON report and test log in Builds.
The release candidate is a separate ARM64 package, `dist/robots-test.deb`.
The hosted runner needs Linux ARM64, Go, Bash, GNU tar, gzip and ar.
GitHub Actions only runs the Go checks. Never commit credentials or deployment keys.
