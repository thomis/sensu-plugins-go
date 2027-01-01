package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/thomis/sensu-plugins-go/pkg/check"
)

const (
	// real output of chronyc 4.8, reference time is 2027-01-01 12:16:29 UTC
	sampleSynced   = "7AE3CEC3,2a01:4f8:0:a112::2:2,3,1798805789.460390620,0.000000000,0.000008680,0.000027254,-6.274,0.001,0.026,0.016247740,0.018574482,2.0,Normal\n"
	sampleUnsynced = "00000000,,0,0.000000000,0.000000000,0.000000000,0.000000000,0.000,0.000,0.000,1.000000000,1.000000000,0.0,Not synchronised\n"
)

var (
	sampleRefTime = time.Unix(1798805789, 0).UTC()
	defaults      = options{path: "/usr/bin/chronyc", warn: 3600, crit: 7200}
)

// synced returns a tracking that is synchronised, with the given offset in seconds
func synced(offset float64) tracking {
	return tracking{
		referenceID: "7AE3CEC3",
		reference:   "ntp2.hetzner.de",
		stratum:     3,
		refTime:     sampleRefTime,
		offset:      offset,
		leapStatus:  "Normal",
	}
}

// fakeChronyc writes a script that behaves like chronyc and returns its path
func fakeChronyc(t *testing.T, script string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "chronyc")
	err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755)
	assert.NoError(t, err)

	return path
}

// run calls execute with the given arguments and returns the exit code and the path the runner got
func run(t *testing.T, args []string, output string, runErr error, now time.Time) (int, string) {
	t.Helper()

	previous := os.Args
	os.Args = append([]string{"check-chrony"}, args...)
	defer func() { os.Args = previous }()

	code := -1
	usedPath := ""

	c := check.New("CheckChrony")
	c.ExitFn = func(value int) {
		if code == -1 {
			code = value
		}
	}

	execute(c, func(path string) (string, error) {
		usedPath = path
		return output, runErr
	}, now)

	return code, usedPath
}

func TestParseTrackingSynced(t *testing.T) {
	tr, err := parseTracking(sampleSynced)

	assert.NoError(t, err)
	assert.Equal(t, "7AE3CEC3", tr.referenceID)
	assert.Equal(t, "2a01:4f8:0:a112::2:2", tr.reference)
	assert.Equal(t, 3, tr.stratum)
	assert.Equal(t, int64(1798805789), tr.refTime.Unix())
	assert.InDelta(t, 460390620, tr.refTime.Nanosecond(), 1000)
	assert.Equal(t, 0.0, tr.offset)
	assert.Equal(t, "Normal", tr.leapStatus)
}

func TestParseTrackingUnsynced(t *testing.T) {
	tr, err := parseTracking(sampleUnsynced)

	assert.NoError(t, err)
	assert.Equal(t, "00000000", tr.referenceID)
	assert.Equal(t, "", tr.reference)
	assert.Equal(t, 0, tr.stratum)
	assert.Equal(t, int64(0), tr.refTime.Unix())
	assert.Equal(t, leapNotSynchronised, tr.leapStatus)
}

func TestParseTrackingNegativeOffset(t *testing.T) {
	tr, err := parseTracking("D5EFEFA5,ntp2.hetzner.de,2,1798805789.5,-0.012345678,0,0,0,0,0,0,0,64.0,Normal")

	assert.NoError(t, err)
	assert.InDelta(t, -0.012345678, tr.offset, 1e-12)
}

func TestParseTrackingUsesLastLine(t *testing.T) {
	// anything chronyc prints ahead of the values (a warning, windows line ends) is skipped
	tr, err := parseTracking("some warning\r\n" + sampleSynced)

	assert.NoError(t, err)
	assert.Equal(t, 3, tr.stratum)
}

func TestParseTrackingErrors(t *testing.T) {
	cases := map[string]struct {
		output   string
		expected string
	}{
		"empty":          {"", "chronyc returned nothing"},
		"only spaces":    {"  \n\t\n", "chronyc returned nothing"},
		"not the values": {"506 Cannot talk to daemon\n", "unexpected output of chronyc [506 Cannot talk to daemon]"},
		"too few fields": {"7AE3CEC3,host,3,1798805789.4,0.0,Normal", "unexpected output of chronyc"},
		"too many fields": {
			"7AE3CEC3,host,3,1798805789.4,0,0,0,0,0,0,0,0,2.0,Normal,extra", "unexpected output of chronyc"},
		"stratum":   {"7AE3CEC3,host,three,1798805789.4,0,0,0,0,0,0,0,0,2.0,Normal", "unexpected stratum [three]"},
		"ref time":  {"7AE3CEC3,host,3,yesterday,0,0,0,0,0,0,0,0,2.0,Normal", "unexpected reference time [yesterday]"},
		"system":    {"7AE3CEC3,host,3,1798805789.4,fast,0,0,0,0,0,0,0,2.0,Normal", "unexpected system time [fast]"},
		"human one": {"Reference ID    : 7AE3CEC3 (ntp2.hetzner.de)\nLeap status     : Normal\n", "unexpected output of chronyc"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := parseTracking(tc.output)
			assert.ErrorContains(t, err, tc.expected)
		})
	}
}

func TestEvaluateOk(t *testing.T) {
	level, message := evaluate(synced(0.000012), sampleRefTime.Add(5*time.Minute), defaults)

	assert.Equal(t, "ok", level)
	assert.Equal(t, "Synchronised to ntp2.hetzner.de (stratum 3), last update 5 min ago, offset 0.012 ms", message)
}

func TestEvaluateNotSynchronised(t *testing.T) {
	now := sampleRefTime.Add(time.Minute)

	cases := map[string]tracking{
		"leap status": {reference: "ntp2.hetzner.de", stratum: 3, refTime: sampleRefTime, leapStatus: leapNotSynchronised},
		"stratum 0":   {reference: "ntp2.hetzner.de", stratum: 0, refTime: sampleRefTime, leapStatus: "Normal"},
		"no ref time": {reference: "ntp2.hetzner.de", stratum: 3, refTime: time.Unix(0, 0), leapStatus: "Normal"},
	}

	for name, tr := range cases {
		t.Run(name, func(t *testing.T) {
			level, message := evaluate(tr, now, defaults)
			assert.Equal(t, "critical", level)
			assert.Equal(t, "Clock is not synchronised", message)
		})
	}
}

func TestEvaluateAge(t *testing.T) {
	cases := []struct {
		name     string
		age      time.Duration
		level    string
		contains string
	}{
		{"fresh", 2 * time.Second, "ok", "last update 2 s ago"},
		{"exactly warn", 3600 * time.Second, "ok", "last update 1 h ago"},
		{"over warn", 3601 * time.Second, "warning", "last update is older than 1 h"},
		{"exactly crit", 7200 * time.Second, "warning", "last update is older than 1 h"},
		{"over crit", 7201 * time.Second, "critical", "last update is older than 2 h"},
		{"days", 50 * time.Hour, "critical", "last update 50 h ago"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			level, message := evaluate(synced(0), sampleRefTime.Add(tc.age), defaults)
			assert.Equal(t, tc.level, level)
			assert.Contains(t, message, tc.contains)
		})
	}
}

func TestEvaluateReferenceInTheFuture(t *testing.T) {
	// the clock of the check is a little behind the reference time: age is 0, not negative
	level, message := evaluate(synced(0), sampleRefTime.Add(-3*time.Second), defaults)

	assert.Equal(t, "ok", level)
	assert.Contains(t, message, "last update 0 s ago")
}

func TestEvaluateOffset(t *testing.T) {
	now := sampleRefTime.Add(time.Minute)
	withOffsets := options{warn: 3600, crit: 7200, offsetWarn: 100, offsetCrit: 1000}

	cases := []struct {
		name     string
		offset   float64
		options  options
		level    string
		contains string
	}{
		{"off by default", 5, defaults, "ok", "offset 5000.000 ms"},
		{"small", 0.05, withOffsets, "ok", "offset 50.000 ms"},
		{"exactly warn", 0.1, withOffsets, "ok", "offset 100.000 ms"},
		{"over warn", 0.25, withOffsets, "warning", "offset is more than 100 ms"},
		{"over warn, slow clock", -0.25, withOffsets, "warning", "offset 250.000 ms"},
		{"over crit", 1.5, withOffsets, "critical", "offset is more than 1000 ms"},
		{"over crit, slow clock", -1.5, withOffsets, "critical", "offset is more than 1000 ms"},
		{"only warn set", 1.5, options{warn: 3600, crit: 7200, offsetWarn: 100}, "warning", "offset is more than 100 ms"},
		{"only crit set", 0.5, options{warn: 3600, crit: 7200, offsetCrit: 1000}, "ok", "offset 500.000 ms"},
		{"fraction", 0.002, options{warn: 3600, crit: 7200, offsetWarn: 1.5}, "warning", "offset is more than 1.5 ms"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			level, message := evaluate(synced(tc.offset), now, tc.options)
			assert.Equal(t, tc.level, level)
			assert.Contains(t, message, tc.contains)
		})
	}
}

func TestEvaluateCriticalWins(t *testing.T) {
	withOffsets := options{warn: 3600, crit: 7200, offsetWarn: 100, offsetCrit: 1000}

	// old enough for a warning, far enough off for critical
	level, message := evaluate(synced(2), sampleRefTime.Add(90*time.Minute), withOffsets)
	assert.Equal(t, "critical", level)
	assert.Contains(t, message, "offset is more than 1000 ms")

	// old enough for critical, far enough off for a warning
	level, message = evaluate(synced(0.5), sampleRefTime.Add(3*time.Hour), withOffsets)
	assert.Equal(t, "critical", level)
	assert.Contains(t, message, "last update is older than 2 h")
}

func TestName(t *testing.T) {
	assert.Equal(t, "ntp2.hetzner.de", tracking{referenceID: "7AE3CEC3", reference: "ntp2.hetzner.de"}.name())
	assert.Equal(t, "7F7F0101", tracking{referenceID: "7F7F0101"}.name())
}

func TestFormatAge(t *testing.T) {
	cases := map[int]string{
		0:      "0 s",
		1:      "1 s",
		59:     "59 s",
		60:     "1 min",
		61:     "1 min 1 s",
		3599:   "59 min 59 s",
		3600:   "1 h",
		3659:   "1 h",
		3660:   "1 h 1 min",
		7200:   "2 h",
		86400:  "24 h",
		180300: "50 h 5 min",
	}

	for seconds, expected := range cases {
		assert.Equal(t, expected, formatAge(seconds), "%d seconds", seconds)
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		name     string
		options  options
		expected string
	}{
		{"defaults", defaults, ""},
		{"warn equals crit", options{warn: 60, crit: 60}, ""},
		{"all zero", options{}, ""},
		{"offsets", options{warn: 60, crit: 120, offsetWarn: 10, offsetCrit: 20}, ""},
		{"only offset warn", options{warn: 60, crit: 120, offsetWarn: 10}, ""},
		{"only offset crit", options{warn: 60, crit: 120, offsetCrit: 10}, ""},
		{"negative warn", options{warn: -1, crit: 120}, "thresholds must not be negative"},
		{"negative crit", options{warn: 0, crit: -1}, "thresholds must not be negative"},
		{"negative offset warn", options{warn: 60, crit: 120, offsetWarn: -1}, "thresholds must not be negative"},
		{"negative offset crit", options{warn: 60, crit: 120, offsetCrit: -1}, "thresholds must not be negative"},
		{"warn over crit", options{warn: 120, crit: 60}, "warn (120) must not be greater than crit (60)"},
		{"offset warn over crit", options{warn: 60, crit: 120, offsetWarn: 20, offsetCrit: 10},
			"offset-warn (20) must not be greater than offset-crit (10)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.options.validate()
			if tc.expected == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, tc.expected)
		})
	}
}

func TestReport(t *testing.T) {
	cases := map[string]int{"ok": 0, "warning": 1, "critical": 2, "other": 0}

	for level, expected := range cases {
		got := -1
		c := check.New("CheckChrony")
		c.ExitFn = func(code int) { got = code }
		report(c, level, "msg")
		assert.Equal(t, expected, got, "level %q", level)
	}
}

func TestRunChronyc(t *testing.T) {
	path := fakeChronyc(t, `[ "$1" = "-c" ] && [ "$2" = "tracking" ] && [ $# -eq 2 ] || { echo "unexpected arguments: $*"; exit 64; }
printf '%s' '`+sampleSynced+`'`)

	output, err := runChronyc(path)

	assert.NoError(t, err)
	assert.Equal(t, sampleSynced, output)
}

func TestRunChronycDaemonDown(t *testing.T) {
	path := fakeChronyc(t, `echo "506 Cannot talk to daemon"; exit 1`)

	_, err := runChronyc(path)

	assert.ErrorContains(t, err, "unable to run ["+path+"]")
	assert.ErrorContains(t, err, "exit status 1")
	assert.ErrorContains(t, err, "(506 Cannot talk to daemon)")
}

func TestRunChronycFailsSilently(t *testing.T) {
	path := fakeChronyc(t, `exit 3`)

	_, err := runChronyc(path)

	assert.EqualError(t, err, "unable to run ["+path+"]: exit status 3")
}

func TestRunChronycTimeout(t *testing.T) {
	previous := commandTimeout
	commandTimeout = 200 * time.Millisecond
	defer func() { commandTimeout = previous }()

	path := fakeChronyc(t, `exec sleep 30`)

	started := time.Now()
	_, err := runChronyc(path)

	assert.EqualError(t, err, "no answer from ["+path+"] within 200ms")
	assert.Less(t, time.Since(started), 5*time.Second)
}

func TestRunChronycMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no-chronyc-here")

	_, err := runChronyc(path)

	assert.ErrorContains(t, err, "unable to run ["+path+"]")
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestExecute(t *testing.T) {
	fresh := sampleRefTime.Add(10 * time.Second)

	cases := []struct {
		name     string
		args     []string
		output   string
		runErr   error
		now      time.Time
		expected int
	}{
		{"ok with defaults", nil, sampleSynced, nil, fresh, 0},
		{"ok just under warn", nil, sampleSynced, nil, sampleRefTime.Add(59 * time.Minute), 0},
		{"warning with defaults", nil, sampleSynced, nil, sampleRefTime.Add(90 * time.Minute), 1},
		{"critical with defaults", nil, sampleSynced, nil, sampleRefTime.Add(3 * time.Hour), 2},
		{"warning with own thresholds", []string{"-w", "5", "-c", "60"}, sampleSynced, nil, fresh, 1},
		{"critical with own thresholds", []string{"--warn", "1", "--crit", "5"}, sampleSynced, nil, fresh, 2},
		{"offset within thresholds", []string{"-o", "100", "-O", "1000"}, sampleSynced, nil, fresh, 0},
		{"offset warning", []string{"--offset-warn", "100"},
			"7AE3CEC3,host,3,1798805789.4,0.25,0,0,0,0,0,0,0,2.0,Normal", nil, fresh, 1},
		{"offset critical", []string{"--offset-warn", "100", "--offset-crit", "1000"},
			"7AE3CEC3,host,3,1798805789.4,-1.25,0,0,0,0,0,0,0,2.0,Normal", nil, fresh, 2},
		{"not synchronised", nil, sampleUnsynced, nil, fresh, 2},
		{"chronyc fails", nil, "", errors.New("unable to run [/usr/bin/chronyc]: exit status 1"), fresh, 2},
		{"output makes no sense", nil, "506 Cannot talk to daemon\n", nil, fresh, 2},
		{"thresholds make no sense", []string{"-w", "100", "-c", "10"}, sampleSynced, nil, fresh, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _ := run(t, tc.args, tc.output, tc.runErr, tc.now)
			assert.Equal(t, tc.expected, code)
		})
	}
}

func TestExecutePath(t *testing.T) {
	_, path := run(t, nil, sampleSynced, nil, sampleRefTime)
	assert.Equal(t, "/usr/bin/chronyc", path)

	_, path = run(t, []string{"-p", "/usr/local/bin/chronyc"}, sampleSynced, nil, sampleRefTime)
	assert.Equal(t, "/usr/local/bin/chronyc", path)

	// thresholds that make no sense: chronyc is not asked at all
	_, path = run(t, []string{"-w", "100", "-c", "10"}, sampleSynced, nil, sampleRefTime)
	assert.Equal(t, "", path)
}

func TestExecuteWithChronyc(t *testing.T) {
	// the whole way: options, a chronyc that answers, the result
	path := fakeChronyc(t, `printf '%s' '`+sampleSynced+`'`)

	previous := os.Args
	os.Args = []string{"check-chrony", "-p", path}
	defer func() { os.Args = previous }()

	code := -1
	c := check.New("CheckChrony")
	c.ExitFn = func(value int) { code = value }

	execute(c, runChronyc, sampleRefTime.Add(time.Minute))

	assert.Equal(t, 0, code)
}
