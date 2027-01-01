# check-chrony

A Sensu check plugin that asks chrony whether the system clock is synchronised
and when it last heard from its time source. A clock that is cut off from its
NTP servers (a firewall rule, a source that moved) keeps running and drifts
slowly: nothing fails, until certificates, logins or logs stop matching. This
check reports it within hours.

## Features

- **Synchronisation State**: Critical as soon as chrony reports the clock as not synchronised
- **Age of the Last Update**: Warning/critical when chrony has not heard from its source for too long
- **Clock Offset**: Optional thresholds for how far the system clock is off
- **Clear Errors**: A missing `chronyc`, a stopped `chronyd` or a `chronyc` that does not answer is reported as such
- **No Privileges Needed**: `chronyc tracking` works for any user

## Usage

```bash
check-chrony [OPTIONS]
```

### Options

- `-p, --path` - Path of `chronyc` (default: `/usr/bin/chronyc`)
- `-w, --warn` - Warning if the last update is older, in seconds (default: `3600`)
- `-c, --crit` - Critical if the last update is older, in seconds (default: `7200`)
- `-o, --offset-warn` - Warning if the clock is further off, in milliseconds (default: `0`, off)
- `-O, --offset-crit` - Critical if the clock is further off, in milliseconds (default: `0`, off)

The check runs `chronyc -c tracking` and reads three of its values: the
reference time (when chrony last took a measurement from its source), the
system time (how far the clock is off) and the leap status.

## Examples

```bash
# Check with the defaults: warning after 1 hour, critical after 2 hours without an update
check-chrony

# Tighter thresholds for the age of the last update
check-chrony -w 1800 -c 3600

# Also alert when the clock is more than 100 ms (warning) or 1 s (critical) off
check-chrony -o 100 -O 1000

# chronyc somewhere else
check-chrony -p /usr/local/bin/chronyc
```

## Exit Codes

- **0 (OK)**: Clock is synchronised, last update and offset within the thresholds
- **1 (WARNING)**: Last update older than `--warn`, or offset above `--offset-warn`
- **2 (CRITICAL)**: Clock is not synchronised, last update older than `--crit`, or offset above `--offset-crit`
- **2 (ERROR)**: `chronyc` cannot be run, does not answer within 10 seconds, returns something unexpected, or the thresholds make no sense (output starts with `ERROR:`)

## Output Examples

```
CheckChrony OK: Synchronised to 213.239.239.165 (stratum 3), last update 4 min 12 s ago, offset 0.012 ms
CheckChrony WARNING: Synchronised to 213.239.239.165 (stratum 3), last update 1 h 29 min ago, offset 0.431 ms, last update is older than 1 h
CheckChrony CRITICAL: Synchronised to 213.239.239.165 (stratum 3), last update 2 h 59 min ago, offset 1.870 ms, last update is older than 2 h
CheckChrony WARNING: Synchronised to 213.239.239.165 (stratum 3), last update 9 s ago, offset 250.000 ms, offset is more than 100 ms
CheckChrony CRITICAL: Clock is not synchronised
CheckChrony ERROR: unable to run [/usr/bin/chronyc]: exit status 1 (506 Cannot talk to daemon)
CheckChrony ERROR: no answer from [/usr/bin/chronyc] within 10s
CheckChrony ERROR: warn (100) must not be greater than crit (10)
```

## Use Cases

- **Outbound Firewall Rules**: Notice when NTP (UDP 123) to the time servers is blocked
- **Time Source Changes**: Notice when the configured NTP servers moved or went away
- **Stopped Daemon**: Notice when `chronyd` is not running
- **Clock Quality**: Watch the offset on hosts where exact time matters (databases, TOTP, log correlation)

## Notes

- **Choosing the thresholds**: chrony polls a source at most every 1024 seconds
  (`maxpoll 10`, the default), so on a healthy host the last update is never
  much older than 17 minutes. The defaults (1 hour, 2 hours) leave room for a
  few missed polls. With a larger `maxpoll` in `chrony.conf`, raise `--warn`
  and `--crit` accordingly.
- **What "not synchronised" means**: chrony reports the leap status
  `Not synchronised` after a start until it has selected a source, and again
  when it has lost all of them for a long time. Between these two, a host that
  lost its sources still counts as synchronised: that is what the age of the
  last update is for.
- **Offset**: the system time of `chronyc tracking`, as an absolute value. chrony
  corrects the clock by slewing, so this is normally far below a millisecond.
  The offset thresholds are off by default; when only one of them is set, only
  that level is reported.
- **When both are over a threshold**: critical wins over warning, and of two
  findings on the same level the age of the last update is the one reported.
- **Reference**: shown as chrony reports it with `-c`, i.e. the address of the
  source. For a reference clock without an address the reference id is shown.
- **Platform**: needs chrony (`chronyc`) on the host, which is the default on
  RHEL, Rocky, Alma, Fedora and recent Debian/Ubuntu installations. It does not
  read `systemd-timesyncd` or `ntpd`.
